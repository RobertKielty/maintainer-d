package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"maintainerd/model"
)

// The scanner services onboarding stats page: one row for each project and
// scanning service being onboarded. A project is being onboarded when staff have
// chosen the service for it (so it has a team there) and its recorded onboarding
// issue is open. The repository figures are read from the service in the
// background and recorded; the page is served from the recorded readings, so it
// opens at once and keeps the last good reading, with its age, when the service
// is down.

const (
	// scannerReadingMaxAge is how old a reading may get before it is read again.
	scannerReadingMaxAge = 5 * time.Minute
	// scannerStaleAfter is the age after which a row is marked out of date.
	scannerStaleAfter = 15 * time.Minute
	// scannerRetryAfterFailure stops a page that is polled during an outage from
	// reading again at once; a forced refresh ignores it.
	scannerRetryAfterFailure = time.Minute
	scannerRefreshTimeout    = 10 * time.Minute
	scannerReadConcurrency   = 4
	fossaTeamURLPrefix       = "https://app.fossa.com/account/settings/organization/teams/"
)

type scannerStatsRow struct {
	ProjectID uint   `json:"projectId"`
	Project   string `json:"project"`
	IssueURL  string `json:"issueUrl"`
	Service   string `json:"service"`
	TeamName  string `json:"teamName"`
	TeamURL   string `json:"teamUrl"`

	UsersAccepted int  `json:"usersAccepted"`
	UsersSent     int  `json:"usersSent"`
	UsersPercent  *int `json:"usersPercent"`
	// TeamMembers is how many members the team has on the service, however they
	// joined; the invitation figures above only count invitations maintainer-d
	// sent. Nil until it has been read.
	TeamMembers *int `json:"teamMembers"`

	// Scanned, NotAdded and PercentScanned are nil when the figure is unavailable:
	// never read, or (for NotAdded and PercentScanned) no comparison with GitHub.
	Scanned          *int   `json:"scanned"`
	NotAdded         *int   `json:"notAdded"`
	PercentScanned   *int   `json:"percentScanned"`
	NothingToAdd     bool   `json:"nothingToAdd"`
	ComparisonReason string `json:"comparisonReason,omitempty"`
	// Uncounted lists the projects imported into the team that Scanned leaves
	// out, with the reason for each, so Scanned plus len(Uncounted) matches the
	// team's project total on the service.
	Uncounted []uncountedRepo `json:"uncounted"`

	// ReadAt and AgeSeconds describe the last good reading; Stale is set when it is
	// older than scannerStaleAfter. ReadFailed says the latest read failed (a
	// reading may still be shown), and ReadFailure is its plain-language cause.
	ReadAt      *time.Time `json:"readAt"`
	AgeSeconds  *int64     `json:"ageSeconds"`
	Stale       bool       `json:"stale"`
	Refreshing  bool       `json:"refreshing"`
	ReadFailed  bool       `json:"readFailed"`
	ReadFailure string     `json:"readFailure,omitempty"`
}

type scannerStatsResponse struct {
	Rows            []scannerStatsRow `json:"rows"`
	IssuesAvailable bool              `json:"issuesAvailable"`
	IssuesReason    string            `json:"issuesReason,omitempty"`
	Refreshing      bool              `json:"refreshing"`
	// LastReadAt is the latest good reading across the rows.
	LastReadAt *time.Time `json:"lastReadAt"`
}

// roundPercent rounds part/whole to a whole percentage, half up, except that a
// value above zero never shows as 0% and a value below 100 never shows as 100%.
func roundPercent(part, whole int) int {
	if whole <= 0 {
		return 0
	}
	rounded := (part*100*2 + whole) / (whole * 2)
	if part > 0 && rounded == 0 {
		return 1
	}
	if part < whole && rounded >= 100 {
		return 99
	}
	return rounded
}

func intPtr(v int) *int { return &v }

// scannerCandidate is a project being onboarded onto FOSSA.
type scannerCandidate struct {
	project model.Project
	team    model.RemoteTeam
	issue   onboardingIssueSummary
}

type scannerRefreshState struct {
	mu       sync.Mutex
	running  bool
	inFlight map[uint]bool
}

func (st *scannerRefreshState) isRefreshing(projectID uint) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.inFlight[projectID]
}

func (st *scannerRefreshState) anyRefreshing() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.running
}

// scannerCandidates lists the projects being onboarded onto FOSSA. issuesOK is
// false, with a plain reason, when GitHub's list of open issues cannot be had.
func (s *server) scannerCandidates(ctx context.Context) (candidates []scannerCandidate, issuesOK bool, reason string, err error) {
	serviceID, err := s.getFossaServiceID()
	if err != nil {
		return nil, false, "", fmt.Errorf("FOSSA service lookup: %w", err)
	}
	openIssues, issuesErr := s.getOnboardingIssuesRaw(ctx)
	if issuesErr != nil {
		s.logger.Printf("web-bff: scanner stats: open issue list unavailable: %v", issuesErr)
		return nil, false, "The list of open onboarding issues could not be read from GitHub.", nil
	}
	byURL := make(map[string]onboardingIssueSummary, len(openIssues))
	for _, issue := range openIssues {
		byURL[strings.ToLower(strings.TrimSpace(issue.URL))] = issue
	}

	var teams []model.RemoteTeam
	if err := s.store.DB().Where("service_id = ?", serviceID).Find(&teams).Error; err != nil {
		return nil, false, "", fmt.Errorf("list FOSSA teams: %w", err)
	}
	teamByProject := make(map[uint]model.RemoteTeam, len(teams))
	ids := make([]uint, 0, len(teams))
	for _, team := range teams {
		if _, seen := teamByProject[team.ProjectID]; !seen {
			ids = append(ids, team.ProjectID)
		}
		teamByProject[team.ProjectID] = team
	}
	if len(ids) == 0 {
		return nil, true, "", nil
	}
	var projects []model.Project
	if err := s.store.DB().Where("id IN ?", ids).Find(&projects).Error; err != nil {
		return nil, false, "", fmt.Errorf("list projects: %w", err)
	}
	for _, project := range projects {
		if project.OnboardingIssue == nil {
			continue
		}
		issue, open := byURL[strings.ToLower(strings.TrimSpace(*project.OnboardingIssue))]
		if !open {
			continue
		}
		candidates = append(candidates, scannerCandidate{project: project, team: teamByProject[project.ID], issue: issue})
	}
	return candidates, true, "", nil
}

func (s *server) scannerReadings(serviceID uint) (map[uint]model.ScannerReading, error) {
	var readings []model.ScannerReading
	if err := s.store.DB().Where("service_id = ?", serviceID).Find(&readings).Error; err != nil {
		return nil, err
	}
	out := make(map[uint]model.ScannerReading, len(readings))
	for _, reading := range readings {
		out[reading.ProjectID] = reading
	}
	return out, nil
}

// invitationCounts returns, for each project, how many invitations were sent and
// how many were accepted with the maintainer now on the team.
func (s *server) invitationCounts(serviceID uint, projectIDs []uint) (sent, onTeam map[uint]int, err error) {
	sent, onTeam = map[uint]int{}, map[uint]int{}
	if len(projectIDs) == 0 {
		return sent, onTeam, nil
	}
	var rows []struct {
		ProjectID uint
		Sent      int
		OnTeam    int
	}
	err = s.store.DB().Raw(`
		SELECT project_id,
		       COUNT(*) AS sent,
		       COUNT(*) FILTER (WHERE status = 'accepted' AND team_assignment_status = 'done') AS on_team
		FROM service_invitations
		WHERE service_id = ? AND project_id IN ? AND deleted_at IS NULL
		GROUP BY project_id`, serviceID, projectIDs).Scan(&rows).Error
	if err != nil {
		return nil, nil, err
	}
	for _, row := range rows {
		sent[row.ProjectID], onTeam[row.ProjectID] = row.Sent, row.OnTeam
	}
	return sent, onTeam, nil
}

func issueProjectName(issue onboardingIssueSummary, fallback string) string {
	if name := strings.TrimSpace(issue.ProjectName); name != "" {
		return name
	}
	const prefix = "[PROJECT ONBOARDING]"
	if i := strings.Index(issue.Title, prefix); i >= 0 {
		if name := strings.TrimSpace(issue.Title[i+len(prefix):]); name != "" {
			return name
		}
	}
	return fallback
}

// scannerStats builds the page's data from recorded readings, starting a
// background read of any that are old. It never waits for the service.
func (s *server) scannerStats(ctx context.Context, force bool) (scannerStatsResponse, error) {
	resp := scannerStatsResponse{Rows: []scannerStatsRow{}}
	candidates, issuesOK, reason, err := s.scannerCandidates(ctx)
	if err != nil {
		return resp, err
	}
	resp.IssuesAvailable = issuesOK
	resp.IssuesReason = reason
	if !issuesOK {
		return resp, nil
	}
	serviceID, err := s.getFossaServiceID()
	if err != nil {
		return resp, err
	}
	readings, err := s.scannerReadings(serviceID)
	if err != nil {
		return resp, err
	}
	s.startScannerRefresh(serviceID, candidates, readings, force)

	ids := make([]uint, 0, len(candidates))
	for _, c := range candidates {
		ids = append(ids, c.project.ID)
	}
	sent, onTeam, err := s.invitationCounts(serviceID, ids)
	if err != nil {
		return resp, err
	}
	// Readings may have changed since the first read of them; the rows use the
	// readings as they were, which is fine for one response.
	now := time.Now()
	for _, c := range candidates {
		row := scannerStatsRow{
			ProjectID:     c.project.ID,
			Project:       issueProjectName(c.issue, c.project.Name),
			IssueURL:      c.issue.URL,
			Service:       scanningServiceFossa,
			UsersSent:     sent[c.project.ID],
			UsersAccepted: onTeam[c.project.ID],
			Uncounted:     []uncountedRepo{},
			Refreshing:    s.scannerRefresh.isRefreshing(c.project.ID),
		}
		row.TeamName = fossaTeamName(c.team, c.project)
		row.TeamURL = fossaTeamURLPrefix + fmt.Sprint(c.team.RemoteTeamID)
		if row.UsersSent > 0 {
			row.UsersPercent = intPtr(roundPercent(row.UsersAccepted, row.UsersSent))
		}
		if reading, ok := readings[c.project.ID]; ok {
			applyReading(&row, reading, now)
		}
		if row.ReadAt != nil && (resp.LastReadAt == nil || row.ReadAt.After(*resp.LastReadAt)) {
			at := *row.ReadAt
			resp.LastReadAt = &at
		}
		resp.Rows = append(resp.Rows, row)
	}
	sort.Slice(resp.Rows, func(i, j int) bool {
		return strings.ToLower(resp.Rows[i].Project) < strings.ToLower(resp.Rows[j].Project)
	})
	resp.Refreshing = s.scannerRefresh.anyRefreshing()
	return resp, nil
}

func fossaTeamName(team model.RemoteTeam, project model.Project) string {
	if team.RemoteTeamName != nil && strings.TrimSpace(*team.RemoteTeamName) != "" {
		return strings.TrimSpace(*team.RemoteTeamName)
	}
	return project.Name
}

// applyReading puts a recorded reading's figures and age on a row.
func applyReading(row *scannerStatsRow, reading model.ScannerReading, now time.Time) {
	row.ReadFailed = reading.LastError != ""
	row.ReadFailure = reading.LastError
	if reading.TeamMembers != nil {
		row.TeamMembers = intPtr(*reading.TeamMembers)
	}
	if reading.ReadAt == nil {
		return // never read successfully: the figures stay unavailable
	}
	at := *reading.ReadAt
	row.ReadAt = &at
	age := int64(now.Sub(at).Seconds())
	if age < 0 {
		age = 0
	}
	row.AgeSeconds = &age
	row.Stale = now.Sub(at) > scannerStaleAfter
	row.Scanned = intPtr(reading.ScannedRepos)
	row.ComparisonReason = reading.ComparisonReason
	if reading.UncountedImported != "" {
		var uncounted []uncountedRepo
		if err := json.Unmarshal([]byte(reading.UncountedImported), &uncounted); err == nil && uncounted != nil {
			row.Uncounted = uncounted
		}
	}
	if reading.NotAddedRepos == nil {
		return
	}
	row.NotAdded = intPtr(*reading.NotAddedRepos)
	total := reading.ScannedRepos + *reading.NotAddedRepos
	if total == 0 {
		row.NothingToAdd = true
		return
	}
	row.PercentScanned = intPtr(roundPercent(reading.ScannedRepos, total))
}

// readingFromReport turns a scanning report into the figures to record. ok is
// false, with a plain-language failure, when the service could not be read.
func readingFromReport(report scanningReport) (scanned int, notAdded *int, uncounted []uncountedRepo, comparisonReason, failure string, ok bool) {
	if !report.HasTeam {
		return 0, nil, nil, "", "The project has no FOSSA team.", false
	}
	if !report.Available {
		return 0, nil, nil, "", report.Reason, false
	}
	if report.Comparison.Available {
		missing := report.Comparison.Total - report.Comparison.Imported
		return report.Comparison.Imported, &missing, report.Comparison.Uncounted, "", "", true
	}
	// Without GitHub's list the archived and .project repositories cannot be
	// told apart, so the scanned figure is every repository in the team.
	return report.ImportedCount, nil, nil, report.Comparison.Reason, "", true
}

// recordReading stores the outcome of one read. A failure only records the
// attempt and its cause, so the last good reading stays as it was. members is
// the team's member count, or nil when it was not read (the projects read
// failed) or could not be read, which keeps the count already recorded.
func (s *server) recordReading(serviceID uint, c scannerCandidate, report scanningReport, members *int, at time.Time) error {
	scanned, notAdded, uncounted, reason, failure, ok := readingFromReport(report)
	uncountedJSON := ""
	if len(uncounted) > 0 {
		body, err := json.Marshal(uncounted)
		if err != nil {
			return err
		}
		uncountedJSON = string(body)
	}
	var reading model.ScannerReading
	err := s.store.DB().Where("project_id = ? AND service_id = ?", c.project.ID, serviceID).
		Attrs(model.ScannerReading{ProjectID: c.project.ID, ServiceID: serviceID}).
		FirstOrInit(&reading).Error
	if err != nil {
		return err
	}
	reading.RemoteTeamID = c.team.RemoteTeamID
	reading.AttemptedAt = &at
	if members != nil {
		reading.TeamMembers = members
	}
	if ok {
		reading.ReadAt = &at
		reading.ScannedRepos = scanned
		reading.NotAddedRepos = notAdded
		reading.UncountedImported = uncountedJSON
		reading.ComparisonReason = reason
		reading.LastError = ""
	} else {
		reading.LastError = failure
	}
	return s.store.DB().Save(&reading).Error
}

// startScannerRefresh reads, in the background, every candidate whose reading is
// missing or older than scannerReadingMaxAge (all of them when force is set). Only
// one refresh runs at a time, and a candidate whose last attempt failed a moment
// ago is left alone unless forced.
func (s *server) startScannerRefresh(serviceID uint, candidates []scannerCandidate, readings map[uint]model.ScannerReading, force bool) {
	now := time.Now()
	var due []scannerCandidate
	for _, c := range candidates {
		reading, has := readings[c.project.ID]
		switch {
		case force:
			due = append(due, c)
		case has && reading.AttemptedAt != nil && now.Sub(*reading.AttemptedAt) < scannerRetryAfterFailure && reading.LastError != "":
			// failed a moment ago: do not hammer a service that is down
		case !has || reading.ReadAt == nil || now.Sub(*reading.ReadAt) > scannerReadingMaxAge:
			due = append(due, c)
		}
	}
	if len(due) == 0 {
		return
	}
	state := &s.scannerRefresh
	state.mu.Lock()
	if state.running {
		state.mu.Unlock()
		return
	}
	state.running = true
	if state.inFlight == nil {
		state.inFlight = make(map[uint]bool)
	}
	for _, c := range due {
		state.inFlight[c.project.ID] = true
	}
	state.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), scannerRefreshTimeout)
		defer cancel()
		sem := make(chan struct{}, scannerReadConcurrency)
		var wg sync.WaitGroup
		for _, c := range due {
			wg.Add(1)
			sem <- struct{}{}
			go func(c scannerCandidate) {
				defer wg.Done()
				defer func() { <-sem }()
				project := c.project
				report := s.fossaReport(ctx, &project)
				// The member count is read only when the team's projects were read:
				// if FOSSA is failing for the team, the recorded count stays as it was.
				var members *int
				if report.HasTeam && report.Available {
					if count, err := s.teamMemberCount(ctx, c.team.RemoteTeamID); err != nil {
						s.logger.Printf("web-bff: scanner stats: team members project=%d team=%d: %v", c.project.ID, c.team.RemoteTeamID, err)
					} else {
						members = &count
					}
				}
				if err := s.recordReading(serviceID, c, report, members, time.Now()); err != nil {
					s.logger.Printf("web-bff: scanner stats: record reading project=%d: %v", c.project.ID, err)
				}
				state.mu.Lock()
				delete(state.inFlight, c.project.ID)
				state.mu.Unlock()
			}(c)
		}
		wg.Wait()
		state.mu.Lock()
		state.running = false
		state.mu.Unlock()
	}()
}

func (s *server) handleScannerStats(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	if session == nil || session.Role != roleStaff {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	force := r.Method == http.MethodPost
	if r.Method != http.MethodGet && !force {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	resp, err := s.scannerStats(r.Context(), force)
	if err != nil {
		s.logger.Printf("web-bff: scanner stats: %v", err)
		http.Error(w, "failed to load scanner stats", http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		s.logger.Printf("web-bff: scanner stats encode error: %v", err)
	}
}
