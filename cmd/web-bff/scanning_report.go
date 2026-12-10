package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/go-github/v55/github"

	"maintainerd/db"
	"maintainerd/model"
	"maintainerd/plugins/fossa"
)

// A scanning report says how far a project has got with a license scanning
// service: which of its repositories have been imported into the service's team
// for the project, and which of its GitHub repositories have not. It is built per
// service, so FOSSA's report lives beside any later report for Snyk.

// scanningRepo is a repository imported into a scanning service's team.
type scanningRepo struct {
	Title string `json:"title"`
	// URL is the repository on GitHub; empty when the service holds a repository
	// that is not on GitHub, which is then shown as plain text.
	URL string `json:"url,omitempty"`
}

// missingRepo is a repository of the project that has not been imported.
type missingRepo struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// uncountedRepo is a project imported into the service's team that the
// comparison does not count, with the reason in plain words.
type uncountedRepo struct {
	Title  string `json:"title"`
	URL    string `json:"url,omitempty"`
	Reason string `json:"reason"`
}

const (
	uncountedNotInOrg      = "not in the org"
	uncountedOtherOrg      = "in another GitHub org"
	uncountedArchived      = "archived"
	uncountedMetadata      = "the .project repository"
	uncountedNotOnGitHub   = "not on GitHub"
	uncountedImportedTwice = "imported more than once"
)

type repoComparison struct {
	Available bool   `json:"available"`
	Org       string `json:"org,omitempty"`
	// Reason says, in plain words, why the comparison could not be made.
	Reason string `json:"reason,omitempty"`
	// Total is the project's GitHub repositories that should be imported:
	// archived ones and the .project repository are left out. Imported counts
	// how many of them are imported.
	Total       int           `json:"total"`
	Imported    int           `json:"imported"`
	NotImported []missingRepo `json:"notImported"`
	// Uncounted lists the imported projects left out of Imported, so that
	// Imported plus len(Uncounted) is every project in the team.
	Uncounted []uncountedRepo `json:"uncounted"`
}

type scanningReport struct {
	Service string `json:"service"`
	HasTeam bool   `json:"hasTeam"`
	// Available is false when the service could not be asked; Reason says why and
	// no counts or lists are given, so a failure is never shown as zero.
	Available     bool           `json:"available"`
	Reason        string         `json:"reason,omitempty"`
	Imported      []scanningRepo `json:"imported"`
	ImportedCount int            `json:"importedCount"`
	Comparison    repoComparison `json:"comparison"`
}

// orgRepo is a repository of a GitHub org.
type orgRepo struct {
	Name     string
	FullName string
	URL      string
	Archived bool
}

const (
	reasonFossaDown          = "FOSSA could not be asked right now."
	reasonFossaNotConfigured = "FOSSA is not set up on this server."
	reasonNoGitHubOrg        = "The project has no GitHub org recorded."
	reasonGitHubDown         = "GitHub could not be asked right now."
	metadataRepoName         = ".project"
	orgRepoCacheLifetime     = 5 * time.Minute
	githubReposPageSize      = 100
	githubReposMaxPages      = 50
	scanningServiceFossa     = "FOSSA"
	scanningReportPathEnd    = "/scanning/fossa"
)

var errFossaNotConfigured = errors.New("FOSSA_API_TOKEN not set")

// githubFullName returns the lower-cased "owner/repo" of a FOSSA locator that
// points at GitHub, and the repository's address; ok is false for any other
// kind of locator.
func githubFullName(locator string) (fullName, address string, ok bool) {
	loc := strings.TrimSpace(locator)
	loc = strings.TrimPrefix(loc, "git+")
	if i := strings.Index(loc, "$"); i >= 0 {
		loc = loc[:i]
	}
	loc = strings.TrimPrefix(strings.TrimPrefix(loc, "https://"), "http://")
	const host = "github.com/"
	if !strings.HasPrefix(strings.ToLower(loc), host) {
		return "", "", false
	}
	parts := strings.Split(strings.Trim(loc[len(host):], "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
	if repo == "" {
		return "", "", false
	}
	return strings.ToLower(owner + "/" + repo), "https://github.com/" + owner + "/" + repo, true
}

// compareRepos works out which of a project's GitHub repositories are imported.
// Archived repositories and the .project repository do not count. Names are
// compared ignoring case. Imported projects that do not count (not in the org,
// archived, the .project repository, not on GitHub, or a second import of a
// repository) are listed in Uncounted with the reason, so the counts can be
// reconciled with the team's total on the service.
func compareRepos(org string, imported fossa.ImportedProjects, repos []orgRepo) repoComparison {
	importedNames := make(map[string]struct{}, len(imported.Results))
	for _, project := range imported.Results {
		if name, _, ok := githubFullName(project.Locator); ok {
			importedNames[name] = struct{}{}
		}
	}
	out := repoComparison{Available: true, Org: org, NotImported: []missingRepo{}, Uncounted: uncountedImports(org, imported, repos)}
	for _, repo := range repos {
		if repo.Archived || strings.EqualFold(repo.Name, metadataRepoName) {
			continue
		}
		out.Total++
		if _, ok := importedNames[strings.ToLower(repo.FullName)]; ok {
			out.Imported++
			continue
		}
		out.NotImported = append(out.NotImported, missingRepo{Name: repo.Name, URL: repo.URL})
	}
	sort.Slice(out.NotImported, func(i, j int) bool {
		return strings.ToLower(out.NotImported[i].Name) < strings.ToLower(out.NotImported[j].Name)
	})
	return out
}

// uncountedImports lists the imported projects that compareRepos does not count.
func uncountedImports(org string, imported fossa.ImportedProjects, repos []orgRepo) []uncountedRepo {
	byName := make(map[string]orgRepo, len(repos))
	for _, repo := range repos {
		byName[strings.ToLower(repo.FullName)] = repo
	}
	counted := make(map[string]bool, len(imported.Results))
	out := []uncountedRepo{}
	for _, project := range imported.Results {
		title := strings.TrimSpace(project.Title)
		if title == "" {
			title = strings.TrimSpace(project.Locator)
		}
		name, address, ok := githubFullName(project.Locator)
		if !ok {
			out = append(out, uncountedRepo{Title: title, Reason: uncountedNotOnGitHub})
			continue
		}
		entry := uncountedRepo{Title: title, URL: address}
		repo, inOrg := byName[name]
		switch {
		case !inOrg && !strings.EqualFold(strings.SplitN(name, "/", 2)[0], org):
			entry.Reason = uncountedOtherOrg
		case !inOrg:
			entry.Reason = uncountedNotInOrg
		case repo.Archived:
			entry.Reason = uncountedArchived
		case strings.EqualFold(repo.Name, metadataRepoName):
			entry.Reason = uncountedMetadata
		case counted[name]:
			entry.Reason = uncountedImportedTwice
		default:
			counted[name] = true
			continue
		}
		out = append(out, entry)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
	})
	return out
}

type orgRepoCache struct {
	mu      sync.Mutex
	entries map[string]orgRepoCacheEntry
}

type orgRepoCacheEntry struct {
	repos   []orgRepo
	fetched time.Time
}

// orgRepos lists a GitHub org's repositories, keeping each org's list for a few
// minutes so opening the FOSSA section repeatedly does not repeat the calls.
func (s *server) orgRepos(ctx context.Context, org string) ([]orgRepo, error) {
	key := strings.ToLower(org)
	cache := &s.orgRepoCache
	cache.mu.Lock()
	if entry, ok := cache.entries[key]; ok && time.Since(entry.fetched) < orgRepoCacheLifetime {
		cache.mu.Unlock()
		return entry.repos, nil
	}
	cache.mu.Unlock()

	list := s.listOrgRepos
	if list == nil {
		list = s.listOrgReposFromGitHub
	}
	repos, err := list(ctx, org)
	if err != nil {
		return nil, err
	}
	cache.mu.Lock()
	if cache.entries == nil {
		cache.entries = make(map[string]orgRepoCacheEntry)
	}
	cache.entries[key] = orgRepoCacheEntry{repos: repos, fetched: time.Now()}
	cache.mu.Unlock()
	return repos, nil
}

func (s *server) listOrgReposFromGitHub(ctx context.Context, org string) ([]orgRepo, error) {
	client := s.githubClientForToken(ctx, s.githubToken)
	var out []orgRepo
	collect := func(repos []*github.Repository) {
		for _, repo := range repos {
			out = append(out, orgRepo{
				Name:     repo.GetName(),
				FullName: repo.GetFullName(),
				URL:      repo.GetHTMLURL(),
				Archived: repo.GetArchived(),
			})
		}
	}
	asUser := false
	for page := 1; page <= githubReposMaxPages; page++ {
		var repos []*github.Repository
		var resp *github.Response
		var err error
		if asUser {
			repos, resp, err = client.Repositories.List(ctx, org, &github.RepositoryListOptions{
				ListOptions: github.ListOptions{Page: page, PerPage: githubReposPageSize},
			})
		} else {
			repos, resp, err = client.Repositories.ListByOrg(ctx, org, &github.RepositoryListByOrgOptions{
				ListOptions: github.ListOptions{Page: page, PerPage: githubReposPageSize},
			})
		}
		if err != nil {
			// A GitHub account that is a user, not an org, answers 404 to the org call.
			if !asUser && page == 1 && resp != nil && resp.StatusCode == http.StatusNotFound {
				asUser = true
				page = 0
				continue
			}
			return nil, err
		}
		collect(repos)
		if resp == nil || resp.NextPage == 0 {
			break
		}
	}
	return out, nil
}

// teamProjects returns every repository imported into a FOSSA team.
func (s *server) teamProjects(ctx context.Context, teamID uint) (fossa.ImportedProjects, error) {
	if s.fetchTeamProjects != nil {
		return s.fetchTeamProjects(ctx, teamID)
	}
	client, err := s.fossaClient()
	if err != nil {
		return fossa.ImportedProjects{}, errFossaNotConfigured
	}
	return client.ListTeamProjects(teamID)
}

// teamMemberCount returns how many members a FOSSA team has.
func (s *server) teamMemberCount(ctx context.Context, teamID uint) (int, error) {
	if s.fetchTeamMemberCount != nil {
		return s.fetchTeamMemberCount(ctx, teamID)
	}
	client, err := s.fossaClient()
	if err != nil {
		return 0, errFossaNotConfigured
	}
	return client.TeamMemberCount(teamID)
}

// fossaReport builds the FOSSA scanning report for a project.
func (s *server) fossaReport(ctx context.Context, project *model.Project) scanningReport {
	report := scanningReport{
		Service:    scanningServiceFossa,
		Imported:   []scanningRepo{},
		Comparison: repoComparison{NotImported: []missingRepo{}, Uncounted: []uncountedRepo{}},
	}
	serviceID, err := s.getFossaServiceID()
	if err != nil {
		s.logger.Printf("web-bff: scanning report project=%d: FOSSA service lookup: %v", project.ID, err)
		report.Reason = reasonFossaDown
		return report
	}
	team, err := s.store.GetRemoteTeamByProject(project.ID, serviceID)
	if err != nil {
		s.logger.Printf("web-bff: scanning report project=%d: team lookup: %v", project.ID, err)
		report.Reason = reasonFossaDown
		return report
	}
	if team == nil {
		return report
	}
	report.HasTeam = true

	imported, err := s.teamProjects(ctx, team.RemoteTeamID)
	if err != nil {
		s.logger.Printf("web-bff: scanning report project=%d team=%d: %v", project.ID, team.RemoteTeamID, err)
		if errors.Is(err, errFossaNotConfigured) {
			report.Reason = reasonFossaNotConfigured
		} else {
			report.Reason = reasonFossaDown
		}
		return report
	}
	report.Available = true
	for _, entry := range imported.Results {
		title := strings.TrimSpace(entry.Title)
		if title == "" {
			title = strings.TrimSpace(entry.Locator)
		}
		repo := scanningRepo{Title: title}
		if _, address, ok := githubFullName(entry.Locator); ok {
			repo.URL = address
		}
		report.Imported = append(report.Imported, repo)
	}
	report.ImportedCount = len(report.Imported)

	org := strings.TrimSpace(project.GitHubOrg)
	if org == "" {
		report.Comparison.Reason = reasonNoGitHubOrg
		return report
	}
	report.Comparison.Org = org
	repos, err := s.orgRepos(ctx, org)
	if err != nil {
		s.logger.Printf("web-bff: scanning report project=%d org=%s: %v", project.ID, org, err)
		report.Comparison.Reason = reasonGitHubDown
		return report
	}
	report.Comparison = compareRepos(org, imported, repos)
	return report
}

// handleProjectScanningFossa serves GET /api/projects/{id}/scanning/fossa for
// staff and for maintainers who may see projects.
func (s *server) handleProjectScanningFossa(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	if session == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := parseProjectSubresourceID(r.URL.Path, scanningReportPathEnd)
	if err != nil {
		http.Error(w, "invalid project id", http.StatusBadRequest)
		return
	}
	switch session.Role {
	case roleStaff:
	case roleMaintainer:
		if _, err := s.getMaintainerByLogin(session.Login); err != nil {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
	default:
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	project, err := s.store.GetProjectByID(id)
	if err != nil {
		if errors.Is(err, db.ErrProjectNotFound) {
			http.Error(w, "project not found", http.StatusNotFound)
			return
		}
		s.logger.Printf("web-bff: scanning report project lookup id=%d err=%v", id, err)
		http.Error(w, "failed to load project", http.StatusInternalServerError)
		return
	}
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(s.fossaReport(r.Context(), project)); err != nil {
		s.logger.Printf("web-bff: scanning report encode error: %v", err)
	}
}
