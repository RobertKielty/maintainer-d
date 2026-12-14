package fossa

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	apiBase                    = "https://app.fossa.com/api"
	fossaOrgID                 = "162"
	ErrCodeInviteAlreadyExists = 2011
	ErrCodeUserAlreadyMember   = 2001
)

var (
	ErrTeamAlreadyExists   = errors.New("fossa: team already exists")
	ErrInviteAlreadyExists = errors.New("fossa: invitation already exists")
	ErrUserAlreadyMember   = errors.New("fossa: user is already a member")
	ErrUserNotFound        = errors.New("fossa: user not found")
)

type Client struct {
	APIKey  string
	APIBase string
}

func NewClient(token string) *Client {
	client := &Client{
		APIKey:  token,
		APIBase: apiBase,
	}
	if base := strings.TrimSpace(os.Getenv("FOSSA_API_BASE")); base != "" {
		client.APIBase = base
	}
	return client
}

// FetchFirstPageOfUsers returns an array of User or an error
func (c *Client) FetchFirstPageOfUsers() ([]User, error) {
	req, _ := http.NewRequest("GET", c.APIBase+"/users", nil)
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(resp.Body)
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FetchUsers failed: called $s\n\t\t%s – %s", resp.Status, string(body))
	}
	var users []User
	if err := json.Unmarshal(body, &users); err != nil {
		return nil, err
	}
	return users, nil
}
func (c *Client) FetchUsers() ([]User, error) {
	var allUsers []User
	page := 0
	count := 100 // Adjust this value as per FOSSA API limits
	for {
		// Construct paginated URL
		usersEndpoint := fmt.Sprintf("%s/users?count=%d&page=%d", c.APIBase, count, page)

		req, err := http.NewRequest("GET", usersEndpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request failed: %w", err)
		}

		// Read body early for error handling/logging
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}

		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("FetchUsers failed: %s\n\t\t%s", resp.Status, string(body))
		}

		var users []User
		if err := json.Unmarshal(body, &users); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		allUsers = append(allUsers, users...)

		// If we got fewer users than count, we’re done
		if len(users) < count {
			break
		}
		page++
	}
	log.Printf("fossa: FetchUsers complete pages=%d total=%d", page, len(allUsers))
	return allUsers, nil
}

type Role struct {
	ID    int    `json:"id"`
	Scope string `json:"scope"`
	Name  string `json:"name"`
}

func (c *Client) FetchRoles() ([]Role, error) {
	req, err := http.NewRequest("GET", c.APIBase+"/roles", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("FetchRoles failed: %s – %s", resp.Status, string(body))
	}

	var roles []Role
	if err := json.Unmarshal(body, &roles); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return roles, nil
}

func (c *Client) ResolveTeamAdminRoleID() (int, error) {
	roles, err := c.FetchRoles()
	if err != nil {
		return 0, err
	}
	for _, role := range roles {
		if strings.EqualFold(strings.TrimSpace(role.Scope), "team") &&
			strings.EqualFold(strings.TrimSpace(role.Name), "Team Admin") {
			return role.ID, nil
		}
	}
	return 0, fmt.Errorf("ResolveTeamAdminRoleID: Team Admin role not found")
}

// FetchUserInvitations GETs /api/user-invitations - Retrieves all active (non-expired) user invitations for an
// organization
func (c *Client) FetchUserInvitations() (string, error) {
	req, _ := http.NewRequest("GET", c.APIBase+"/user-invitations", nil)
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	log.Printf("fossa: FetchUserInvitations request url=%s", req.URL.String())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Sprintf("FetchUserInvitations failed %s\n", err), err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(resp.Body)
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("FetchUserInvitations failed: called $s\n\t\t%s – %s", resp.Status, string(body))
	}

	return string(body), nil
}

// HasPendingInvitation performs a check to see if an active invitation exists for the email.
// It relies on FetchUserInvitations and searches for the email within the response body to avoid
// coupling to an unstable API schema.
func (c *Client) HasPendingInvitation(email string) (bool, error) {
	body, err := c.FetchUserInvitations()
	if err != nil {
		return false, err
	}
	emails, _, parsed := extractInvitationEmails(body)
	if !parsed {
		return false, fmt.Errorf("HasPendingInvitation: failed to parse FOSSA user invitations")
	}
	target := normalizeEmail(email)
	for _, candidate := range emails {
		if normalizeEmail(candidate) == target {
			return true, nil
		}
	}
	return false, nil
}

// SendUserInvitation uses email to send an invitation to join this org of FOSSA
func (c *Client) SendUserInvitation(email string) error {
	payload := map[string]string{"email": email}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to encode body: %w", err)
	}

	req, err := http.NewRequest("POST", c.APIBase+"/organizations/"+fossaOrgID+"/invite", bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("FetchUserInvitations failed %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(resp.Body)
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		var fossaErr Error
		if err := json.Unmarshal(body, &fossaErr); err != nil {
			return fmt.Errorf("SendUserInvitation calling json.Unmarshal failed for %s: %s\n\t\t%s", email, resp.Status, string(body))
		}

		switch fossaErr.Code {
		case ErrCodeInviteAlreadyExists:
			return fmt.Errorf("%w: %s", ErrInviteAlreadyExists, fossaErr.Message)
		case ErrCodeUserAlreadyMember:
			return fmt.Errorf("%w: %s", ErrUserAlreadyMember, fossaErr.Message)
		default:
			return fmt.Errorf("SendUserInvitation failed for %s (code %d): %s – %s",
				email, fossaErr.Code, resp.Status, fossaErr.Message)
		}
	}

	return nil
}

// DeleteUserInvitation attempts to delete a pending invitation for the given email.
func (c *Client) DeleteUserInvitation(email string) error {
	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("DeleteUserInvitation: email is required")
	}
	escaped := url.PathEscape(email)
	req, err := http.NewRequest("DELETE", c.APIBase+"/user-invitations/"+escaped, nil)
	if err != nil {
		return fmt.Errorf("DeleteUserInvitation: failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("DeleteUserInvitation: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("DeleteUserInvitation failed for %s: %s – %s", email, resp.Status, string(body))
	}
	return nil
}

// FetchUserInvitationEmails returns a set of pending invitation emails discovered from FOSSA.
// It relies on the structured JSON response from FOSSA.
func (c *Client) FetchUserInvitationEmails() (map[string]struct{}, error) {
	body, err := c.FetchUserInvitations()
	if err != nil {
		return nil, err
	}
	emails, invitesCount, parsed := extractInvitationEmails(body)
	if parsed {
		log.Printf("fossa: FetchUserInvitationEmails parsed_json=%d emails=%d", invitesCount, len(emails))
	}
	if parsed && len(emails) == 0 {
		log.Printf("fossa: FetchUserInvitationEmails empty_emails_from_json invites=%d", invitesCount)
	}
	if len(emails) == 0 {
		log.Printf("fossa: FetchUserInvitationEmails parsed=0")
	} else {
		log.Printf("fossa: FetchUserInvitationEmails parsed=%d", len(emails))
	}
	emailSet := make(map[string]struct{})
	for _, email := range emails {
		emailSet[strings.ToLower(email)] = struct{}{}
	}
	return emailSet, nil
}

type invitationEmail struct {
	Email string `json:"email"`
}

func extractInvitationEmails(body string) ([]string, int, bool) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, 0, false
	}
	var invites []invitationEmail
	if err := json.Unmarshal([]byte(body), &invites); err != nil {
		log.Printf("fossa: FetchUserInvitationEmails json_parse_failed err=%v", err)
		return nil, 0, false
	}
	emails := make([]string, 0, len(invites))
	for _, invite := range invites {
		email := strings.TrimSpace(invite.Email)
		if email == "" {
			continue
		}
		emails = append(emails, email)
	}
	return emails, len(invites), true
}

// FetchTeam retrieves a team by its name from the list of all teams or returns an error if the team is not found.
func (c *Client) FetchTeam(name string) (*Team, error) {
	teams, err := c.FetchTeams()
	if err != nil {
		return nil, fmt.Errorf("failed to find team with name %s, FOSSA Error was %v", name, err)
	}
	for _, team := range teams {
		if team.Name == name {
			return &team, nil
		}
	}
	return nil, fmt.Errorf("failed to find team with name %s", name)
}

// FetchTeams calls GET /api/teams
func (c *Client) FetchTeams() ([]Team, error) {
	req, _ := http.NewRequest("GET", c.APIBase+"/teams", nil)
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			return
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list teams failed: %s – %s", resp.Status, string(body))
	}

	var teams []Team
	if err := json.NewDecoder(resp.Body).Decode(&teams); err != nil {
		return nil, err
	}
	return teams, nil
}

// FetchTeamUserEmails calls GET /api/teams/{id}/members
func (c *Client) FetchTeamUserEmails(teamID uint) ([]string, error) {
	members, _, err := c.FetchTeamMembersRaw(teamID)
	if err != nil {
		return nil, err
	}
	emails := make([]string, 0, len(members.Results))
	for _, result := range members.Results {
		emails = append(emails, result.Email)
	}
	return emails, nil
}

// FetchTeamMembersRaw calls GET /api/teams/{id}/members and returns parsed members plus raw response body.
func (c *Client) FetchTeamMembersRaw(teamID uint) (TeamMembers, []byte, error) {
	teamMemberEndpoint := fmt.Sprintf("%s/teams/%d/members", c.APIBase, teamID)
	log.Printf("fossa: FetchTeamUserEmails request teamID=%d url=%s", teamID, teamMemberEndpoint)
	req, _ := http.NewRequest("GET", teamMemberEndpoint, nil)
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return TeamMembers{}, nil, err
	}
	defer func(Body io.ReadCloser) {
		if err := Body.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "error closing response body: %v\n", err)
		}
	}(resp.Body)

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return TeamMembers{}, body, fmt.Errorf("list team users failed: %s – %s", resp.Status, string(body))
	}
	var members TeamMembers
	if err := json.Unmarshal(body, &members); err != nil {
		return TeamMembers{}, body, fmt.Errorf("list team users failed json.Unmarshal: %w", err)
	}
	log.Printf("fossa: FetchTeamUserEmails response teamID=%d status=%s total=%d", teamID, resp.Status, members.TotalCount)
	return members, body, nil
}

// FetchTeamMembers returns all members for a team, paginating through results.
func (c *Client) FetchTeamMembers(teamID uint) ([]TeamMember, error) {
	var allMembers []TeamMember
	page := 0
	count := 100
	log.Printf("fossa: FetchTeamMembers start teamID=%d", teamID)
	for {
		endpoint := fmt.Sprintf("%s/teams/%d/members?count=%d&page=%d", c.APIBase, teamID, count, page)
		req, err := http.NewRequest("GET", endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Accept", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("list team users failed: %s – %s", resp.Status, string(body))
		}
		var members TeamMembers
		if err := json.Unmarshal(body, &members); err != nil {
			return nil, fmt.Errorf("list team users failed json.Unmarshal returned: %w", err)
		}
		log.Printf("fossa: FetchTeamMembers page=%d teamID=%d status=%s count=%d total=%d", page, teamID, resp.Status, len(members.Results), members.TotalCount)
		allMembers = append(allMembers, members.Results...)
		if len(members.Results) < count {
			break
		}
		page++
	}
	log.Printf("fossa: FetchTeamMembers complete teamID=%d total=%d", teamID, len(allMembers))
	return allMembers, nil
}

// TeamMemberCount returns how many members a FOSSA team has, as its Members tab
// shows them. One request is enough: FOSSA reports the total on every page. It
// uses the same bounded HTTP client as ListTeamProjects, so a slow FOSSA cannot
// hold a background read open.
func (c *Client) TeamMemberCount(teamID uint) (int, error) {
	endpoint := fmt.Sprintf("%s/teams/%d/members", c.APIBase, teamID)
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	resp, err := teamProjectsClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("count team members: %w", err)
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if readErr != nil {
		return 0, fmt.Errorf("failed to read response body: %w", readErr)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return 0, fmt.Errorf("FOSSA returned HTTP %d counting team %d members%s", resp.StatusCode, teamID, errorDetail(body))
	}
	var members TeamMembers
	if err := json.Unmarshal(body, &members); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}
	if members.TotalCount > len(members.Results) {
		return members.TotalCount, nil
	}
	return len(members.Results), nil
}

// AddUserToTeamByEmail attempts to add a user to a FOSSA team by email.
// If roleID is not 0, it will be included; otherwise the server default role is used.
// Returns ErrUserAlreadyMember for idempotent behavior when applicable.
func (c *Client) AddUserToTeamByEmail(teamID uint, email string, roleID int) error {
	_, err := c.AddUserToTeamByEmailWithResponse(teamID, email, roleID)
	return err
}

type TeamAddResponse struct {
	Status string
	Body   []byte
	UserID uint
	RoleID int
}

// AddUserToTeamByEmailWithResponse attempts to add a user to a FOSSA team by email and returns raw response data.
func (c *Client) AddUserToTeamByEmailWithResponse(teamID uint, email string, roleID int) (*TeamAddResponse, error) {
	log.Printf("AddUserToTeamByEmail: teamID=%d email=%s roleID=%d", teamID, email, roleID)

	// The FOSSA API expects a bulk users payload to /teams/{id}/users with action=add.
	// We must provide user IDs, so resolve the user by email first.
	uid, err := c.findUserIDByEmail(email)
	log.Printf("AddUserToTeamByEmailWithResponse: findUserIDByEmail returned userID=%d err=%v", uid, err)
	if err != nil {
		return nil, fmt.Errorf("findUserIDByEmail: %w", err)
	}

	bodyPayload := map[string]interface{}{
		"users": []map[string]interface{}{
			{
				"id":     uid,
				"userId": uid,
			},
		},
		"action": "add",
	}
	if roleID != 0 {
		bodyPayload["users"].([]map[string]interface{})[0]["roleId"] = roleID
	}
	jsonBody, err := json.Marshal(bodyPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode body: %w", err)
	}
	log.Printf("AddUserToTeamByEmailWithResponse: payload=%v", bodyPayload)
	teamsUsersEndpoint := fmt.Sprintf("%s/teams/%d/users", c.APIBase, teamID)
	req, err := http.NewRequest("PUT", teamsUsersEndpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated || resp.StatusCode == http.StatusNoContent {
		log.Printf("AddUserToTeamByEmailWithResponse: added teamID=%d userID=%d status=%s", teamID, uid, resp.Status)
		return &TeamAddResponse{Status: resp.Status, Body: body, UserID: uid, RoleID: roleID}, nil
	}

	// Attempt to decode known FOSSA error schema
	var fossaErr Error
	if err := json.Unmarshal(body, &fossaErr); err == nil {
		switch fossaErr.Code {
		case ErrCodeUserAlreadyMember:
			return &TeamAddResponse{Status: resp.Status, Body: body, UserID: uid, RoleID: roleID}, fmt.Errorf("%w: %s", ErrUserAlreadyMember, fossaErr.Message)
		default:
			return &TeamAddResponse{Status: resp.Status, Body: body, UserID: uid, RoleID: roleID}, fmt.Errorf("AddUserToTeamByEmailWithResponse failed (code %d): %s – %s", fossaErr.Code, resp.Status, fossaErr.Message)
		}
	}
	// Fallback: unknown error format
	return &TeamAddResponse{Status: resp.Status, Body: body, UserID: uid, RoleID: roleID}, fmt.Errorf("AddUserToTeamByEmailWithResponse failed: %s – %s", resp.Status, string(body))
}

// FindUserIDByEmail resolves a FOSSA user ID by email.
func (c *Client) FindUserIDByEmail(email string) (uint, error) {
	return c.findUserIDByEmail(email)
}

// findUserIDByEmail searches the user list for a matching email and returns the user ID.
func (c *Client) findUserIDByEmail(email string) (uint, error) {
	log.Printf("findUserIDByEmail: email=%q", email)
	users, err := c.FetchUsers()
	if err != nil {
		return 0, err
	}
	target := normalizeEmail(email)
	if target == "" {
		return 0, ErrUserNotFound
	}

	for _, u := range users {
		if normalizeEmail(u.Email) == target {
			return u.ID, nil
		}
		if u.GitHub.Email != nil && normalizeEmail(*u.GitHub.Email) == target {
			return u.ID, nil
		}
		if u.Bitbucket.Email != nil && normalizeEmail(*u.Bitbucket.Email) == target {
			return u.ID, nil
		}
	}
	return 0, ErrUserNotFound
}

func normalizeEmail(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// GetTeamId searches a slice of Team objects by name.
// Returns the team’s ID if found, or an error “team not found” if not.
func (c *Client) GetTeamId(teams []Team, name string) (uint, error) {
	for _, t := range teams {
		if t.Name == name {
			return t.ID, nil
		}
	}
	return 0, fmt.Errorf("team not found: %q", name)
}

// FetchTeamsMap returns a map of FOSSA Teams keyed by the name of the team
func (c *Client) FetchTeamsMap() (map[string]Team, error) {
	ta, err := c.FetchTeams()
	if err != nil {
		log.Printf("FOSSA client, FetchTeamsMap:Error fetching teams: %v", err)
		return nil, err
	}
	tm := map[string]Team{}

	for i, team := range ta {
		tm[team.Name] = ta[i]
	}
	return tm, nil
}

// GetTeam returns a *@Team object for the team called @name if it can be retrieved and exists on FOSSA or
// a nil Team and an error if FOSSA cannot find the team.
func (c *Client) GetTeam(teamID uint) (*Team, error) {

	req, err := http.NewRequest("GET", c.APIBase+"/teams/"+strconv.FormatUint(uint64(teamID), 10), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("FetchTeams failed %w", err)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	var team Team
	if err := json.Unmarshal(body, &team); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &team, nil
}

func (c *Client) CreateTeam(name string) (*Team, error) {
	payload := map[string]string{"name": name}
	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to encode body: %w", err)
	}

	req, err := http.NewRequest("POST", c.APIBase+"/teams", bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var fossaErr Error
		if err := json.Unmarshal(body, &fossaErr); err == nil {
			switch fossaErr.Code {
			case 2003:
				var team *Team
				if err := json.Unmarshal(body, &team); err != nil {
					return nil, fmt.Errorf("failed to decode response: %w", err)
				}
				team, err = c.FetchTeam(name)
				if err != nil {
					return nil, fmt.Errorf("CreateTeam: failed to fetch existing team after team-already-exists error: %w", err)
				}
				if team != nil {
					return team, nil // We disregard the team-already-exists error
				}
			default:
				return nil, fmt.Errorf("CreateTeam failed with FOSSA error code %d: %s – %s", fossaErr.Code, fossaErr.Name, fossaErr.Message)
			}
		}
		// Fallback: unknown error format
		return nil, fmt.Errorf("CreateTeam failed: %s\n\tResponse: %s", resp.Status, string(body))
	}

	var team Team
	if err := json.Unmarshal(body, &team); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &team, nil
}

// FetchImportedRepos returns the repositories imported into the FOSSA team
// teamID and their count. The list is complete, not just the first page, and an
// error from FOSSA is returned as an error, never as an empty list.
func (c *Client) FetchImportedRepos(teamID uint) (int, ImportedProjects, error) {
	team, err := c.GetTeam(teamID)
	if err != nil {
		return 0, ImportedProjects{}, fmt.Errorf("call to c.GetTeam(%d) returned %w", teamID, err)
	}
	if team == nil {
		return 0, ImportedProjects{}, fmt.Errorf("team not found %d", teamID)
	}
	repos, err := c.ListTeamProjects(teamID)
	if err != nil {
		return 0, ImportedProjects{}, err
	}
	return repos.TotalCount, repos, nil
}

const (
	// teamProjectsPageSize is the largest page FOSSA serves for a team's projects.
	teamProjectsPageSize = 50
	// maxTeamProjectsPages stops a misbehaving response from looping forever; it
	// allows 10,000 repositories.
	maxTeamProjectsPages = 200
)

// teamProjectsClient has a timeout, unlike http.DefaultClient, so a slow FOSSA
// cannot hold a page load open.
var teamProjectsClient = &http.Client{Timeout: 30 * time.Second}

// ListTeamProjects returns every project (a repository, in CNCF terms) in the
// FOSSA team teamID, reading all pages. FOSSA's error responses are returned as
// errors. The returned TotalCount is the number of entries returned, so the count
// and the list always agree.
func (c *Client) ListTeamProjects(teamID uint) (ImportedProjects, error) {
	var all ImportedProjects
	reported := -1
	for page := 1; page <= maxTeamProjectsPages; page++ {
		endpoint := fmt.Sprintf("%s/teams/%d/projects?page=%d&pageSize=%d", c.APIBase, teamID, page, teamProjectsPageSize)
		req, err := http.NewRequest(http.MethodGet, endpoint, nil)
		if err != nil {
			return ImportedProjects{}, fmt.Errorf("failed to create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+c.APIKey)
		req.Header.Set("Accept", "application/json")
		resp, err := teamProjectsClient.Do(req)
		if err != nil {
			return ImportedProjects{}, fmt.Errorf("list team projects: %w", err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			return ImportedProjects{}, fmt.Errorf("failed to read response body: %w", readErr)
		}
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			return ImportedProjects{}, fmt.Errorf("FOSSA returned HTTP %d listing team %d projects%s", resp.StatusCode, teamID, errorDetail(body))
		}
		var pageResult ImportedProjects
		if err := json.Unmarshal(body, &pageResult); err != nil {
			return ImportedProjects{}, fmt.Errorf("failed to decode response: %w", err)
		}
		reported = pageResult.TotalCount
		all.Results = append(all.Results, pageResult.Results...)
		if len(pageResult.Results) == 0 || len(all.Results) >= reported {
			break
		}
	}
	if reported >= 0 && len(all.Results) < reported {
		return ImportedProjects{}, fmt.Errorf("FOSSA reported %d projects for team %d but only %d could be read", reported, teamID, len(all.Results))
	}
	all.Page = 1
	all.PageSize = len(all.Results)
	all.TotalCount = len(all.Results)
	return all, nil
}

// errorDetail returns ": <message>" from a FOSSA error body, or "".
func errorDetail(body []byte) string {
	var apiErr Error
	if err := json.Unmarshal(body, &apiErr); err == nil && strings.TrimSpace(apiErr.Message) != "" {
		return ": " + strings.TrimSpace(apiErr.Message)
	}
	return ""
}

type TeamMember struct {
	UserID   uint   `json:"userId"`
	RoleID   int    `json:"roleId"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type TeamMembers struct {
	Results    []TeamMember `json:"results"`
	PageSize   int          `json:"pageSize"`
	Page       int          `json:"page"`
	TotalCount int          `json:"totalCount"`
}

// Team models a single team object from GET /api/teams
type Team struct {
	ID               uint      `json:"id"`
	OrganizationID   uint      `json:"organizationId"`
	Name             string    `json:"name"`
	DefaultRoleID    int       `json:"defaultRoleId"`
	AutoAddUsers     bool      `json:"autoAddUsers"`
	UniqueIdentifier string    `json:"uniqueIdentifier"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	TeamUsers        []struct {
		UserID uint `json:"userId"`
		RoleID int  `json:"roleId"`
	} `json:"teamUsers"`
	TeamReleaseGroupsCount int `json:"teamReleaseGroupsCount"`
	TeamProjectsCount      int `json:"teamProjectsCount"`
}

// User models the JSON returned by GET /api/users/{id}
type User struct {
	ID             uint        `json:"id"`
	Username       string      `json:"username"`
	Email          string      `json:"email"`
	EmailVerified  bool        `json:"email_verified"`
	Demo           bool        `json:"demo"`
	Super          bool        `json:"super"`
	Joined         time.Time   `json:"joined"`
	LastVisit      time.Time   `json:"last_visit"`
	TermsAgreed    *time.Time  `json:"terms_agreed"`
	FullName       string      `json:"full_name"`
	Phone          string      `json:"phone"`
	Role           string      `json:"role"`
	OrganizationID uint        `json:"organizationId"`
	SSOOnly        bool        `json:"sso_only"`
	Enabled        bool        `json:"enabled"`
	HasSetPassword *bool       `json:"has_set_password"`
	InstallAdmin   *bool       `json:"install_admin"`
	CreatedAt      time.Time   `json:"createdAt"`
	UpdatedAt      time.Time   `json:"updatedAt"`
	UserRole       interface{} `json:"userRole"`
	Tokens         []struct {
		ID         uint      `json:"id"`
		Name       string    `json:"name"`
		IsDisabled bool      `json:"isDisabled"`
		UpdatedAt  time.Time `json:"updatedAt"`
		CreatedAt  time.Time `json:"createdAt"`
		Meta       struct {
			PushOnly bool `json:"pushOnly"`
		} `json:"meta"`
	} `json:"tokens"`
	GitHub struct {
		Name      *string `json:"name"`
		Email     *string `json:"email"`
		AvatarURL string  `json:"avatar_url"`
	} `json:"github"`
	Bitbucket struct {
		Name      *string `json:"name"`
		Email     *string `json:"email"`
		AvatarURL string  `json:"avatar_url"`
	} `json:"bitbucketCloud"`
	TeamUsers []struct {
		RoleID int `json:"roleId"`
		Team   struct {
			ID   uint   `json:"id"`
			Name string `json:"name"`
		} `json:"team"`
	} `json:"teamUsers"`
	Organization struct {
		ID          uint   `json:"id"`
		Title       string `json:"title"`
		AccessLevel string `json:"access_level"`
	} `json:"organization"`
}

type ImportedProjects struct {
	Results []struct {
		Title   string `json:"title"`
		Locator string `json:"locator"`
	} `json:"results"`
	PageSize   int `json:"pageSize"`
	Page       int `json:"page"`
	TotalCount int `json:"totalCount"`
}

type Error struct {
	UUID           string `json:"uuid"`
	Code           int    `json:"code"`
	Message        string `json:"message"`
	Name           string `json:"name"`
	HTTPStatusCode int    `json:"httpStatusCode"`
}

// ImportedProjectLinks for each imported project in projects takes the Title and Locator fields and uses them to create
// an unordered list of clickable projects in markdown format for use in GitHub Issue comments
func (c *Client) ImportedProjectLinks(projects ImportedProjects) string {
	if len(projects.Results) == 0 {
		return ""
	}

	var b strings.Builder
	for _, proj := range projects.Results {
		if proj.Title == "" {
			continue
		}

		link := formatLocator(proj.Locator)
		if link == "" {
			link = proj.Locator
		}

		fmt.Fprintf(&b, "- [%s](%s)\n", proj.Title, link)
	}

	return strings.TrimSpace(b.String())
}

func formatLocator(locator string) string {
	if locator == "" {
		return ""
	}

	loc := strings.TrimPrefix(locator, "git+")
	if !strings.HasPrefix(loc, "http") && !strings.Contains(loc, "://") {
		loc = "https://" + loc
	}

	u, err := url.Parse(loc)
	if err != nil || u.Host == "" {
		return ""
	}

	u.Host = strings.TrimSuffix(u.Host, ":")

	if !strings.HasSuffix(u.Path, ".git") && strings.HasSuffix(locator, ".git") {
		u.Path += ".git"
	}

	return u.String()
}
