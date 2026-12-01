package dotproject

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strings"

	"maintainerd/model"

	"github.com/google/go-github/v55/github"
	"gopkg.in/yaml.v3"
)

const (
	DefaultRepoName        = ".project"
	ImporterVersion        = "dot-project-discovery/v1"
	SupportedSchemaVersion = "1.0.0"
	maintainersFileName    = "maintainers.yaml"
)

var (
	ErrDotProjectRepoNotFound = errors.New("dot-project repo not found")
	ErrDotProjectFileNotFound = errors.New("dot-project file not found")
)

type ParseStatus string

const (
	ParseStatusMissing           ParseStatus = "missing"
	ParseStatusParsed            ParseStatus = "parsed"
	ParseStatusUnsupportedSchema ParseStatus = "unsupported_schema"
	ParseStatusInvalidYAML       ParseStatus = "invalid_yaml"
	ParseStatusInvalidShape      ParseStatus = "invalid_shape"
)

type RepositoryClient interface {
	GetDefaultBranch(ctx context.Context, owner, repo string) (string, error)
	GetFile(ctx context.Context, owner, repo, ref, path string) (*FetchedFile, error)
	ListFiles(ctx context.Context, owner, repo, ref, path string) ([]ListedFile, error)
	// GetCommitSHA resolves ref (a branch name) to the commit SHA it points
	// at, so a permalink built from a file fetched at ref can be pinned to
	// a specific commit rather than drifting with the branch.
	GetCommitSHA(ctx context.Context, owner, repo, ref string) (string, error)
}

type FetchedFile struct {
	Path    string
	BlobURL string
	RawURL  string
	ETag    string
	Body    string
}

type ListedFile struct {
	Path string
}

type FileDiscovery struct {
	Path     string
	Exists   bool
	BlobURL  string
	RawURL   string
	ETag     string
	BodyHash string
	Body     string
	// CommitSHA is the commit the default branch pointed at when this file
	// was fetched - the file's blob SHA is not usable here, since a
	// permalink needs the commit, not the blob hash.
	CommitSHA string
}

type DiscoveryResult struct {
	Org      string
	RepoName string

	RepoExists    bool
	RepoRef       string
	DefaultBranch string

	ProjectFile      FileDiscovery
	MaintainersFile  FileDiscovery
	SecurityFile     FileDiscovery
	ContributingFile FileDiscovery
	GovernanceFile   FileDiscovery

	MaintainersFilename string
	SchemaVersion       string
	SchemaSupported     bool
	MaintainerCount     *uint
	// Teams holds every team parsed from the maintainers file, managed or
	// not, when it parsed; nil otherwise. Sync, auto-add and LFX enrichment
	// read it instead of re-parsing the body.
	Teams                  []ParsedTeam
	ProjectParseStatus     ParseStatus
	MaintainersParseStatus ParseStatus
	ProjectParseError      string
	MaintainersParseError  string
}

type Discoverer struct {
	Client RepositoryClient
}

func (d *Discoverer) Discover(ctx context.Context, project model.Project) (*DiscoveryResult, error) {
	if d == nil || d.Client == nil {
		return nil, errors.New("dot-project discoverer client is required")
	}

	org := strings.TrimSpace(project.GitHubOrg)
	if org == "" {
		return nil, errors.New("project github org is required")
	}

	result := &DiscoveryResult{
		Org:                    org,
		RepoName:               DefaultRepoName,
		RepoRef:                repoRef(org),
		ProjectParseStatus:     ParseStatusMissing,
		MaintainersParseStatus: ParseStatusMissing,
	}

	defaultBranch, err := d.Client.GetDefaultBranch(ctx, org, DefaultRepoName)
	if err != nil {
		if errors.Is(err, ErrDotProjectRepoNotFound) {
			return result, nil
		}
		return nil, fmt.Errorf("get default branch for %s/%s: %w", org, DefaultRepoName, err)
	}

	result.RepoExists = true
	result.DefaultBranch = defaultBranch

	commitSHA, err := d.Client.GetCommitSHA(ctx, org, DefaultRepoName, defaultBranch)
	if err != nil && !errors.Is(err, ErrDotProjectRepoNotFound) {
		return nil, fmt.Errorf("get commit sha for %s/%s@%s: %w", org, DefaultRepoName, defaultBranch, err)
	}

	// Every read below must come from the one commit the whole discovery is
	// attributed to: fetching at the moving branch name instead would let a
	// push between calls hand back bodies and line numbers from a different
	// commit than the recorded CommitSHA and provenance.
	fetchRef := defaultBranch
	if strings.TrimSpace(commitSHA) != "" {
		fetchRef = commitSHA
	}

	projectFile, err := d.fetchOptionalFile(ctx, org, fetchRef, "project.yaml", commitSHA)
	if err != nil {
		return nil, err
	}
	result.ProjectFile = projectFile
	if result.ProjectFile.Exists {
		result.SchemaVersion, result.SchemaSupported, result.ProjectParseStatus, result.ProjectParseError =
			parseProjectYAML(result.ProjectFile)
	}

	maintainersFile, err := d.fetchMaintainersFile(ctx, org, fetchRef, commitSHA)
	if err != nil {
		return nil, err
	}
	result.MaintainersFile = maintainersFile
	if result.MaintainersFile.Exists {
		result.MaintainersFilename = result.MaintainersFile.Path
		teams, count, status, parseErr := parseMaintainersYAML(result.MaintainersFile)
		result.Teams = teams
		result.MaintainerCount = count
		result.MaintainersParseStatus = status
		result.MaintainersParseError = parseErr
	}

	securityFile, err := d.fetchOptionalFile(ctx, org, fetchRef, "SECURITY.md", commitSHA)
	if err != nil {
		return nil, err
	}
	result.SecurityFile = securityFile

	contributingFile, err := d.fetchOptionalFile(ctx, org, fetchRef, "CONTRIBUTING.md", commitSHA)
	if err != nil {
		return nil, err
	}
	result.ContributingFile = contributingFile

	governanceFile, err := d.fetchOptionalFile(ctx, org, fetchRef, "GOVERNANCE.md", commitSHA)
	if err != nil {
		return nil, err
	}
	result.GovernanceFile = governanceFile

	return result, nil
}

func (d *Discoverer) fetchMaintainersFile(ctx context.Context, org, ref, commitSHA string) (FileDiscovery, error) {
	path, ok, err := d.findMaintainersPath(ctx, org, ref)
	if err != nil {
		return FileDiscovery{}, err
	}
	if !ok {
		return FileDiscovery{}, nil
	}
	return d.fetchOptionalFile(ctx, org, ref, path, commitSHA)
}

func (d *Discoverer) findMaintainersPath(ctx context.Context, org, ref string) (string, bool, error) {
	files, err := d.Client.ListFiles(ctx, org, DefaultRepoName, ref, "")
	if err != nil {
		return "", false, fmt.Errorf("list %s/%s root: %w", org, DefaultRepoName, err)
	}
	for _, file := range files {
		path := strings.TrimSpace(file.Path)
		if strings.EqualFold(path, maintainersFileName) {
			return path, true, nil
		}
	}
	return "", false, nil
}

func (d *Discoverer) fetchOptionalFile(ctx context.Context, org, ref, path, commitSHA string) (FileDiscovery, error) {
	fetched, err := d.Client.GetFile(ctx, org, DefaultRepoName, ref, path)
	if err != nil {
		if errors.Is(err, ErrDotProjectFileNotFound) {
			return FileDiscovery{}, nil
		}
		return FileDiscovery{}, fmt.Errorf("fetch %s/%s %s: %w", org, DefaultRepoName, path, err)
	}

	return FileDiscovery{
		Path:      fetched.Path,
		Exists:    true,
		BlobURL:   fetched.BlobURL,
		RawURL:    fetched.RawURL,
		ETag:      fetched.ETag,
		BodyHash:  hashBody(fetched.Body),
		Body:      fetched.Body,
		CommitSHA: commitSHA,
	}, nil
}

type projectYAML struct {
	SchemaVersion string `yaml:"schema_version"`
}

func parseProjectYAML(file FileDiscovery) (string, bool, ParseStatus, string) {
	raw := projectYAML{}
	if err := yaml.Unmarshal([]byte(file.Body), &raw); err != nil {
		return "", false, ParseStatusInvalidYAML, err.Error()
	}
	version := strings.TrimSpace(raw.SchemaVersion)
	if version == "" {
		return "", false, ParseStatusInvalidShape, "schema_version is required"
	}
	if version != SupportedSchemaVersion {
		return version, false, ParseStatusUnsupportedSchema, fmt.Sprintf("unsupported schema version %q", version)
	}
	return version, true, ParseStatusParsed, ""
}

func parseMaintainersYAML(file FileDiscovery) ([]ParsedTeam, *uint, ParseStatus, string) {
	teams, status, parseErr := ParseMaintainerTeams(file.Body)
	if status != ParseStatusParsed {
		return nil, nil, status, parseErr
	}
	count := ManagedMemberCount(teams)
	return teams, &count, ParseStatusParsed, ""
}

// MaintainerEntry is a single maintainer team member together with the
// 1-based line it appears on in the source YAML, so a caller can build a
// commit-pinned permalink to the exact line that granted maintainer status,
// and the name of the team that granted it.
type MaintainerEntry struct {
	Handle   string
	Line     int
	TeamName string
}

// ParsedTeam is one team from a maintainers.yaml file: its informational
// name, its `managed` flag exactly as written (nil when absent), and its
// members in file order, each with the line it appears on.
type ParsedTeam struct {
	Name    string
	Managed *bool
	Members []MaintainerEntry
}

// IsManaged mirrors .project's Team.IsManaged() (cncf/automation#602): a
// team is managed unless it explicitly says `managed: false`. The team's
// name never decides this.
func (t ParsedTeam) IsManaged() bool {
	return t.Managed == nil || *t.Managed
}

// ParseMaintainerTeams parses every team out of a maintainers.yaml body using
// yaml.Node decoding, which preserves line numbers that a typed
// yaml.Unmarshal would discard.
//
// Every team is returned, managed or not, so callers decide what to do with
// unmanaged teams. A member listed on several teams appears in each of them;
// within one team a repeated handle is kept once. The file is rejected when
// it has no managed team, or when its managed teams have no members - the
// same conditions .project's own validation enforces.
func ParseMaintainerTeams(body string) ([]ParsedTeam, ParseStatus, string) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(body), &doc); err != nil {
		return nil, ParseStatusInvalidYAML, err.Error()
	}
	root := &doc
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}

	maintainersNode := resolveAlias(mappingValue(root, "maintainers"))
	if maintainersNode == nil || maintainersNode.Kind != yaml.SequenceNode || len(maintainersNode.Content) == 0 {
		return nil, ParseStatusInvalidShape, "maintainers must contain at least one entry"
	}

	teams := []ParsedTeam{}
	for _, maintainerGroup := range maintainersNode.Content {
		maintainerGroup = resolveAlias(maintainerGroup)
		teamsNode := resolveAlias(mappingValue(maintainerGroup, "teams"))
		if teamsNode == nil || teamsNode.Kind != yaml.SequenceNode {
			continue
		}
		for _, team := range teamsNode.Content {
			team = resolveAlias(team)
			parsed := ParsedTeam{}
			if nameNode := resolveAlias(mappingValue(team, "name")); nameNode != nil && nameNode.Kind == yaml.ScalarNode {
				parsed.Name = nameNode.Value
			}
			if managedNode := resolveAlias(mappingValue(team, "managed")); managedNode != nil {
				if managedNode.Kind != yaml.ScalarNode || managedNode.ShortTag() != "!!bool" {
					return nil, ParseStatusInvalidShape, fmt.Sprintf(
						"team %q has a non-boolean managed value", parsed.Name)
				}
				managed := strings.EqualFold(managedNode.Value, "true")
				parsed.Managed = &managed
			}
			membersNode := resolveAlias(mappingValue(team, "members"))
			if membersNode != nil && membersNode.Kind == yaml.SequenceNode {
				seen := make(map[string]struct{})
				for _, member := range membersNode.Content {
					member = resolveAlias(member)
					// A non-scalar member (e.g. `- {github: alice}`) has an
					// empty Value; skipping it silently would report a parsed
					// roster missing that maintainer, so the whole file must
					// be rejected as malformed instead. ScalarNode also covers
					// YAML nulls, booleans, and numbers (`- null`, `- 123`),
					// so the string tag must be checked too, or those become
					// bogus handles instead of being rejected.
					if member.Kind != yaml.ScalarNode || member.ShortTag() != "!!str" {
						return nil, ParseStatusInvalidShape, fmt.Sprintf(
							"maintainer team member at line %d is not a plain string", member.Line)
					}
					normalized := normalizeHandle(member.Value)
					if normalized == "" {
						continue
					}
					if _, exists := seen[normalized]; exists {
						continue
					}
					seen[normalized] = struct{}{}
					parsed.Members = append(parsed.Members, MaintainerEntry{Handle: normalized, Line: member.Line, TeamName: parsed.Name})
				}
			}
			teams = append(teams, parsed)
		}
	}

	managedTeams := 0
	managedMembers := 0
	for _, team := range teams {
		if team.IsManaged() {
			managedTeams++
			managedMembers += len(team.Members)
		}
	}
	if managedTeams == 0 {
		return nil, ParseStatusInvalidShape, "no managed team found"
	}
	if managedMembers == 0 {
		return nil, ParseStatusInvalidShape, "managed teams have no members"
	}
	return teams, ParseStatusParsed, ""
}

// ManagedHandles returns the de-duplicated, sorted handles of every member of
// a managed team - the set .project provisions CNCF resources to.
func ManagedHandles(teams []ParsedTeam) []string {
	seen := make(map[string]struct{})
	for _, team := range teams {
		if !team.IsManaged() {
			continue
		}
		for _, member := range team.Members {
			seen[member.Handle] = struct{}{}
		}
	}
	result := make([]string, 0, len(seen))
	for handle := range seen {
		result = append(result, handle)
	}
	sort.Strings(result)
	return result
}

// ManagedMemberCount is the displayed `.project` maintainer count: the number
// of distinct members across managed teams.
func ManagedMemberCount(teams []ParsedTeam) uint {
	return uint(len(ManagedHandles(teams)))
}

// ParseProjectMaintainerEntries returns one entry per distinct managed-team
// member, attributed to the first managed team (in file order) that lists
// them, sorted by handle. Members only on unmanaged teams are left out.
func ParseProjectMaintainerEntries(body string) ([]MaintainerEntry, ParseStatus, string) {
	teams, status, parseErr := ParseMaintainerTeams(body)
	if status != ParseStatusParsed {
		return nil, status, parseErr
	}
	return managedEntries(teams), ParseStatusParsed, ""
}

func managedEntries(teams []ParsedTeam) []MaintainerEntry {
	seen := make(map[string]MaintainerEntry)
	for _, team := range teams {
		if !team.IsManaged() {
			continue
		}
		for _, member := range team.Members {
			if _, exists := seen[member.Handle]; exists {
				continue
			}
			seen[member.Handle] = member
		}
	}
	result := make([]MaintainerEntry, 0, len(seen))
	for _, entry := range seen {
		result = append(result, entry)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Handle < result[j].Handle })
	return result
}

// mappingValue returns the value node for key in a mapping node, or nil if
// node is not a mapping or the key is absent.
// resolveAlias follows a YAML alias node to the node it points to. A typed
// yaml.Unmarshal resolves aliases transparently, but node-based decoding
// (used here to preserve line numbers) surfaces an anchored value
// (`members: *maintainers`) as Kind == yaml.AliasNode, not the Kind of
// whatever it references - every Kind check below must see through that or
// a valid anchored list is misreported as empty/malformed.
func resolveAlias(node *yaml.Node) *yaml.Node {
	if node != nil && node.Kind == yaml.AliasNode {
		return node.Alias
	}
	return node
}

func mappingValue(node *yaml.Node, key string) *yaml.Node {
	node = resolveAlias(node)
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return resolveAlias(node.Content[i+1])
		}
	}
	return nil
}

// ParseProjectMaintainerHandles returns the sorted, de-duplicated handles of
// every managed-team member.
func ParseProjectMaintainerHandles(body string) ([]string, ParseStatus, string) {
	teams, status, parseErr := ParseMaintainerTeams(body)
	if status != ParseStatusParsed {
		return nil, status, parseErr
	}
	return ManagedHandles(teams), ParseStatusParsed, ""
}

func normalizeHandle(raw string) string {
	handle := strings.TrimSpace(raw)
	handle = strings.TrimPrefix(handle, "@")
	handle = strings.ToLower(handle)
	return handle
}

func hashBody(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

func repoRef(org string) string {
	return fmt.Sprintf("https://github.com/%s/%s", org, DefaultRepoName)
}

func blobRef(org, branch, path string) string {
	return fmt.Sprintf("https://github.com/%s/%s/blob/%s/%s", org, DefaultRepoName, branch, path)
}

func rawRef(org, branch, path string) string {
	return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", org, DefaultRepoName, branch, path)
}

type GitHubRepositoryClient struct {
	Client *github.Client
}

func (c *GitHubRepositoryClient) GetDefaultBranch(ctx context.Context, owner, repo string) (string, error) {
	if c == nil || c.Client == nil {
		return "", errors.New("github client is required")
	}
	repository, resp, err := c.Client.Repositories.Get(ctx, owner, repo)
	if err != nil {
		if isGitHubNotFound(resp, err) {
			return "", ErrDotProjectRepoNotFound
		}
		return "", err
	}
	return strings.TrimSpace(repository.GetDefaultBranch()), nil
}

func (c *GitHubRepositoryClient) GetFile(ctx context.Context, owner, repo, ref, path string) (*FetchedFile, error) {
	if c == nil || c.Client == nil {
		return nil, errors.New("github client is required")
	}
	file, _, resp, err := c.Client.Repositories.GetContents(ctx, owner, repo, path, &github.RepositoryContentGetOptions{Ref: ref})
	if err != nil {
		if isGitHubNotFound(resp, err) {
			return nil, ErrDotProjectFileNotFound
		}
		return nil, err
	}
	if file == nil {
		return nil, ErrDotProjectFileNotFound
	}

	body, err := file.GetContent()
	if err != nil {
		return nil, err
	}

	etag := ""
	if resp != nil {
		etag = resp.Header.Get("ETag")
	}

	fetched := &FetchedFile{
		Path:    path,
		BlobURL: strings.TrimSpace(file.GetHTMLURL()),
		RawURL:  strings.TrimSpace(file.GetDownloadURL()),
		ETag:    etag,
		Body:    body,
	}
	if fetched.BlobURL == "" {
		fetched.BlobURL = blobRef(owner, ref, path)
	}
	if fetched.RawURL == "" {
		fetched.RawURL = rawRef(owner, ref, path)
	}
	return fetched, nil
}

func (c *GitHubRepositoryClient) GetCommitSHA(ctx context.Context, owner, repo, ref string) (string, error) {
	if c == nil || c.Client == nil {
		return "", errors.New("github client is required")
	}
	branch, resp, err := c.Client.Repositories.GetBranch(ctx, owner, repo, ref, false)
	if err != nil {
		if isGitHubNotFound(resp, err) {
			return "", ErrDotProjectRepoNotFound
		}
		return "", err
	}
	return strings.TrimSpace(branch.GetCommit().GetSHA()), nil
}

func (c *GitHubRepositoryClient) ListFiles(ctx context.Context, owner, repo, ref, path string) ([]ListedFile, error) {
	if c == nil || c.Client == nil {
		return nil, errors.New("github client is required")
	}
	_, dir, resp, err := c.Client.Repositories.GetContents(ctx, owner, repo, path, &github.RepositoryContentGetOptions{Ref: ref})
	if err != nil {
		if isGitHubNotFound(resp, err) {
			return nil, ErrDotProjectFileNotFound
		}
		return nil, err
	}
	files := make([]ListedFile, 0, len(dir))
	for _, entry := range dir {
		if entry == nil {
			continue
		}
		files = append(files, ListedFile{Path: strings.TrimSpace(entry.GetPath())})
	}
	return files, nil
}

// GitHubUserProfileClient implements GitHubProfileResolver against the real
// GitHub API.
type GitHubUserProfileClient struct {
	Client *github.Client
}

// GetMaintainerName returns the profile's "Name" field, or "" when the
// profile has none set or the account is gone (404) - either way there is no
// name to give, not an error worth failing a sync run over.
func (c *GitHubUserProfileClient) GetMaintainerName(ctx context.Context, githubHandle string) (string, error) {
	if c == nil || c.Client == nil {
		return "", errors.New("github client is required")
	}
	user, resp, err := c.Client.Users.Get(ctx, githubHandle)
	if err != nil {
		if isGitHubNotFound(resp, err) {
			return "", nil
		}
		return "", err
	}
	if user == nil {
		return "", nil
	}
	return strings.TrimSpace(user.GetName()), nil
}

func isGitHubNotFound(resp *github.Response, err error) bool {
	if resp != nil && resp.StatusCode == 404 {
		return true
	}
	var ghErr *github.ErrorResponse
	if errors.As(err, &ghErr) && ghErr.Response != nil && ghErr.Response.StatusCode == 404 {
		return true
	}
	return false
}
