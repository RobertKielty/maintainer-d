package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maintainerd/db"
	"maintainerd/model"
	"maintainerd/plugins/fossa"
)

func imported(locators ...string) fossa.ImportedProjects {
	var out fossa.ImportedProjects
	for _, locator := range locators {
		out.Results = append(out.Results, struct {
			Title   string `json:"title"`
			Locator string `json:"locator"`
		}{Title: locator, Locator: locator})
	}
	out.TotalCount = len(out.Results)
	return out
}

func repo(org, name string, archived bool) orgRepo {
	return orgRepo{Name: name, FullName: org + "/" + name, URL: "https://github.com/" + org + "/" + name, Archived: archived}
}

func TestGitHubFullNameReadsFossaLocators(t *testing.T) {
	for locator, want := range map[string]string{
		"git+github.com/Acme/Widget":        "acme/widget",
		"git+github.com/acme/widget$main":   "acme/widget",
		"git+github.com/acme/widget.git":    "acme/widget",
		"https://github.com/acme/widget":    "acme/widget",
		"git+github.com/acme/widget/subdir": "acme/widget",
		"custom+162/internal-tool":          "",
		"git+gitlab.com/acme/widget":        "",
		"git+github.com/acme":               "",
		"":                                  "",
	} {
		got, address, ok := githubFullName(locator)
		assert.Equal(t, want, got, locator)
		assert.Equal(t, want != "", ok, locator)
		if ok {
			assert.Contains(t, address, "https://github.com/", locator)
		}
	}
}

func TestCompareReposLeavesOutArchivedAndMetadataRepos(t *testing.T) {
	org := "acme"
	repos := []orgRepo{
		repo(org, "api", false), repo(org, "web", false), repo(org, "docs", false),
		repo(org, ".project", false), repo(org, ".Project", false), repo(org, "legacy", true),
	}
	got := compareRepos(org, imported("git+github.com/acme/api", "git+github.com/ACME/WEB$main", "git+github.com/other/elsewhere", "custom+1/internal"), repos)

	assert.True(t, got.Available)
	assert.Equal(t, 3, got.Total, "api, web and docs count; .project and the archived repo do not")
	assert.Equal(t, 2, got.Imported, "names are compared ignoring case; other orgs and non-GitHub entries do not count")
	require.Len(t, got.NotImported, 1)
	assert.Equal(t, "docs", got.NotImported[0].Name)
	assert.Equal(t, "https://github.com/acme/docs", got.NotImported[0].URL)
}

// Every imported project is either counted or listed as uncounted with a reason,
// so the counts reconcile with the team's total on FOSSA (openGemini had 29
// projects but 28 counted: one repository no longer existed in the org).
func TestCompareReposListsEveryUncountedImportWithItsReason(t *testing.T) {
	const org = "acme"
	repos := []orgRepo{repo(org, "api", false), repo(org, "web", false), repo(org, "old", true), repo(org, ".project", false)}
	projects := imported(
		"git+github.com/acme/api",
		"git+github.com/acme/web",
		"git+github.com/acme/web$release", // a second import of web
		"git+github.com/acme/demo",        // deleted from the org
		"git+github.com/other/elsewhere",  // another org
		"git+github.com/acme/old",         // archived
		"git+github.com/acme/.project",    // the metadata repository
		"custom+162/internal-tool",        // not on GitHub
	)
	got := compareRepos(org, projects, repos)

	assert.Equal(t, 2, got.Imported)
	reasons := map[string]string{}
	for _, entry := range got.Uncounted {
		reasons[entry.Title] = entry.Reason
	}
	assert.Equal(t, map[string]string{
		"git+github.com/acme/web$release": uncountedImportedTwice,
		"git+github.com/acme/demo":        uncountedNotInOrg,
		"git+github.com/other/elsewhere":  uncountedOtherOrg,
		"git+github.com/acme/old":         uncountedArchived,
		"git+github.com/acme/.project":    uncountedMetadata,
		"custom+162/internal-tool":        uncountedNotOnGitHub,
	}, reasons)
	assert.Equal(t, len(projects.Results), got.Imported+len(got.Uncounted), "counted plus uncounted is every project in the team")
	for _, entry := range got.Uncounted {
		if entry.Reason == uncountedNotOnGitHub {
			assert.Empty(t, entry.URL)
		} else {
			assert.NotEmpty(t, entry.URL)
		}
	}
}

func TestCompareReposHasNoUncountedWhenEverythingCounts(t *testing.T) {
	const org = "acme"
	got := compareRepos(org, imported("git+github.com/acme/api"), []orgRepo{repo(org, "api", false)})
	assert.NotNil(t, got.Uncounted, "an empty list, never null, so the page need not guard against it")
	assert.Empty(t, got.Uncounted)
}

func TestCompareReposOrdersMissingRepos(t *testing.T) {
	org := "acme"
	got := compareRepos(org, imported(), []orgRepo{repo(org, "zeta", false), repo(org, "Alpha", false), repo(org, "mid", false)})
	require.Len(t, got.NotImported, 3)
	assert.Equal(t, []string{"Alpha", "mid", "zeta"}, []string{got.NotImported[0].Name, got.NotImported[1].Name, got.NotImported[2].Name})
	assert.Zero(t, got.Imported)
}

func TestCompareReposEverythingImportedAndNothingToImport(t *testing.T) {
	org := "acme"
	all := compareRepos(org, imported("git+github.com/acme/a", "git+github.com/acme/b"), []orgRepo{repo(org, "a", false), repo(org, "b", false)})
	assert.Equal(t, 2, all.Total)
	assert.Equal(t, 2, all.Imported)
	assert.Empty(t, all.NotImported)

	none := compareRepos(org, imported(), []orgRepo{repo(org, ".project", false), repo(org, "old", true)})
	assert.Zero(t, none.Total)
	assert.True(t, none.Available)
	assert.Empty(t, none.NotImported)
}

func TestCompareReposListsALargeTeamInFull(t *testing.T) {
	org := "big"
	var locators []string
	var repos []orgRepo
	for i := 0; i < 120; i++ {
		locators = append(locators, fmt.Sprintf("git+github.com/big/repo-%03d", i))
		repos = append(repos, repo(org, fmt.Sprintf("repo-%03d", i), false))
	}
	repos = append(repos, repo(org, "not-imported", false))
	got := compareRepos(org, imported(locators...), repos)
	assert.Equal(t, 121, got.Total)
	assert.Equal(t, 120, got.Imported)
	assert.Len(t, got.NotImported, 1)
}

func scanningFixture(t *testing.T) (*server, model.Project, model.Project, model.Project) {
	t.Helper()
	dbConn := setupPostgresTestDB(t)
	now := time.Now()

	fossaService := model.Service{Name: "FOSSA"}
	require.NoError(t, dbConn.Create(&fossaService).Error)
	withOrg := model.Project{Name: "With Org", Maturity: model.Sandbox, GitHubOrg: "acme"}
	noOrg := model.Project{Name: "No Org", Maturity: model.Sandbox}
	noTeam := model.Project{Name: "No Team", Maturity: model.Sandbox, GitHubOrg: "acme"}
	for _, p := range []*model.Project{&withOrg, &noOrg, &noTeam} {
		require.NoError(t, dbConn.Create(p).Error)
	}
	for _, link := range []struct {
		project model.Project
		teamID  uint
	}{{withOrg, 501}, {noOrg, 502}} {
		name := link.project.Name
		require.NoError(t, dbConn.Create(&model.RemoteTeam{
			ProjectID: link.project.ID, ServiceID: fossaService.ID, RemoteTeamID: link.teamID, RemoteTeamName: &name,
		}).Error)
	}

	s := &server{
		store:      db.NewSQLStore(dbConn),
		sessions:   newSessionStore(log.New(io.Discard, "", 0)),
		cookieName: defaultSessionCookieName,
		logger:     log.New(io.Discard, "", 0),
	}
	s.sessions.Set(session{ID: "staff", Login: "staff-tester", Role: roleStaff, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	s.sessions.Set(session{ID: "stranger", Login: "nobody", Role: roleMaintainer, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	return s, withOrg, noOrg, noTeam
}

func scanningRequest(t *testing.T, s *server, projectID uint, sessionID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/projects/%d/scanning/fossa", projectID), nil)
	req.AddCookie(&http.Cookie{Name: s.cookieName, Value: sessionID})
	rec := httptest.NewRecorder()
	s.requireSession(http.HandlerFunc(s.handleProject)).ServeHTTP(rec, req)
	return rec
}

func decodeReport(t *testing.T, rec *httptest.ResponseRecorder) scanningReport {
	t.Helper()
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var report scanningReport
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&report))
	return report
}

func TestScanningReportEndpoint(t *testing.T) {
	s, withOrg, noOrg, noTeam := scanningFixture(t)
	var teamsAsked []uint
	s.fetchTeamProjects = func(_ context.Context, teamID uint) (fossa.ImportedProjects, error) {
		teamsAsked = append(teamsAsked, teamID)
		return imported("git+github.com/acme/api", "custom+1/internal"), nil
	}
	orgCalls := 0
	s.listOrgRepos = func(_ context.Context, org string) ([]orgRepo, error) {
		orgCalls++
		return []orgRepo{repo(org, "api", false), repo(org, "web", false), repo(org, ".project", false)}, nil
	}

	report := decodeReport(t, scanningRequest(t, s, withOrg.ID, "staff"))
	assert.Equal(t, "FOSSA", report.Service)
	assert.True(t, report.HasTeam)
	assert.True(t, report.Available)
	assert.Equal(t, 2, report.ImportedCount)
	require.Len(t, report.Imported, 2)
	assert.Equal(t, "https://github.com/acme/api", report.Imported[0].URL)
	assert.Empty(t, report.Imported[1].URL, "a repository not on GitHub has no link")
	assert.True(t, report.Comparison.Available)
	assert.Equal(t, 2, report.Comparison.Total)
	assert.Equal(t, 1, report.Comparison.Imported)
	require.Len(t, report.Comparison.NotImported, 1)
	assert.Equal(t, "web", report.Comparison.NotImported[0].Name)
	assert.Equal(t, []uint{501}, teamsAsked, "the stored FOSSA team id is the one asked about")

	// The org's list is kept, so asking again does not call GitHub again.
	decodeReport(t, scanningRequest(t, s, withOrg.ID, "staff"))
	assert.Equal(t, 1, orgCalls)

	// No GitHub org: the imported repositories still show, the comparison does not.
	noOrgReport := decodeReport(t, scanningRequest(t, s, noOrg.ID, "staff"))
	assert.True(t, noOrgReport.Available)
	assert.Equal(t, 2, noOrgReport.ImportedCount)
	assert.False(t, noOrgReport.Comparison.Available)
	assert.Equal(t, reasonNoGitHubOrg, noOrgReport.Comparison.Reason)

	// No FOSSA team: nothing is asked.
	asked := len(teamsAsked)
	noTeamReport := decodeReport(t, scanningRequest(t, s, noTeam.ID, "staff"))
	assert.False(t, noTeamReport.HasTeam)
	assert.False(t, noTeamReport.Available)
	assert.Len(t, teamsAsked, asked)
}

func TestScanningReportNeverShowsAFailureAsZero(t *testing.T) {
	s, withOrg, _, _ := scanningFixture(t)
	s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return fossa.ImportedProjects{}, errors.New("FOSSA returned HTTP 503: upstream secret detail")
	}
	s.listOrgRepos = func(_ context.Context, org string) ([]orgRepo, error) {
		return []orgRepo{repo(org, "api", false)}, nil
	}

	report := decodeReport(t, scanningRequest(t, s, withOrg.ID, "staff"))
	assert.True(t, report.HasTeam)
	assert.False(t, report.Available)
	assert.Equal(t, reasonFossaDown, report.Reason)
	assert.NotContains(t, report.Reason, "secret", "raw error text is never shown")
	assert.Empty(t, report.Imported)
	assert.Zero(t, report.ImportedCount)
	assert.Empty(t, report.Comparison.NotImported, "what is not imported cannot be known")
	assert.False(t, report.Comparison.Available)
}

func TestScanningReportGitHubFailureKeepsTheImportedList(t *testing.T) {
	s, withOrg, _, _ := scanningFixture(t)
	s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return imported("git+github.com/acme/api"), nil
	}
	s.listOrgRepos = func(context.Context, string) ([]orgRepo, error) { return nil, errors.New("rate limited") }

	report := decodeReport(t, scanningRequest(t, s, withOrg.ID, "staff"))
	assert.True(t, report.Available)
	assert.Equal(t, 1, report.ImportedCount)
	assert.False(t, report.Comparison.Available)
	assert.Equal(t, reasonGitHubDown, report.Comparison.Reason)
}

func TestScanningReportAccess(t *testing.T) {
	s, withOrg, _, _ := scanningFixture(t)
	s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) { return imported(), nil }
	s.listOrgRepos = func(context.Context, string) ([]orgRepo, error) { return nil, nil }

	assert.Equal(t, http.StatusForbidden, scanningRequest(t, s, withOrg.ID, "stranger").Code)
	assert.Equal(t, http.StatusNotFound, scanningRequest(t, s, 9999, "staff").Code)
	assert.Equal(t, http.StatusUnauthorized, scanningRequest(t, s, withOrg.ID, "no-such-session").Code)
}
