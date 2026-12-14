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
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maintainerd/db"
	"maintainerd/model"
	"maintainerd/plugins/fossa"
)

func TestRoundPercent(t *testing.T) {
	for _, tc := range []struct{ part, whole, want int }{
		{3, 8, 38},     // 37.5 rounds half up
		{1, 300, 1},    // above zero is never 0%
		{299, 300, 99}, // below all is never 100%
		{0, 5, 0},
		{5, 5, 100},
		{1, 2, 50},
		{2, 3, 67},
		{1, 3, 33},
	} {
		assert.Equal(t, tc.want, roundPercent(tc.part, tc.whole), "%d of %d", tc.part, tc.whole)
	}
}

func issueSummary(number int, name string) onboardingIssueSummary {
	return onboardingIssueSummary{
		Number:      number,
		Title:       "[PROJECT ONBOARDING] " + name,
		URL:         fmt.Sprintf("https://github.com/cncf/sandbox/issues/%d", number),
		ProjectName: name,
	}
}

type statsFixture struct {
	s        *server
	service  model.Service
	projects map[string]model.Project
	teamID   map[string]uint
	reads    atomic.Int32
}

// statsServer builds a server whose projects are:
//
//	Alpha   FOSSA team 601, org alpha-org, issue 11 open, 5 invitations (3 on the team)
//	Bravo   FOSSA team 602, no GitHub org, issue 12 open, no invitations
//	Closed  FOSSA team 603, issue 13 closed (not in the open list)
//	NoTeam  no FOSSA team, issue 14 open
//	NoIssue FOSSA team 604, no recorded issue
func statsServer(t *testing.T) *statsFixture {
	t.Helper()
	dbConn := setupPostgresTestDB(t)
	f := &statsFixture{projects: map[string]model.Project{}, teamID: map[string]uint{}}
	f.service = model.Service{Name: "FOSSA"}
	require.NoError(t, dbConn.Create(&f.service).Error)

	issueFor := map[string]string{"Alpha": "11", "Bravo": "12", "Closed": "13", "NoTeam": "14"}
	orgFor := map[string]string{"Alpha": "alpha-org"}
	teams := map[string]uint{"Alpha": 601, "Bravo": 602, "Closed": 603, "NoIssue": 604}
	for _, name := range []string{"Alpha", "Bravo", "Closed", "NoTeam", "NoIssue"} {
		project := model.Project{Name: name, Maturity: model.Sandbox, GitHubOrg: orgFor[name]}
		if n, ok := issueFor[name]; ok {
			url := "https://github.com/cncf/sandbox/issues/" + n
			project.OnboardingIssue = &url
		}
		require.NoError(t, dbConn.Create(&project).Error)
		f.projects[name] = project
		if id, ok := teams[name]; ok {
			teamName := name + " Team"
			require.NoError(t, dbConn.Create(&model.RemoteTeam{
				ProjectID: project.ID, ServiceID: f.service.ID, RemoteTeamID: id, RemoteTeamName: &teamName,
			}).Error)
			f.teamID[name] = id
		}
	}
	done := "done"
	for i, status := range []string{"accepted", "accepted", "accepted", "pending", "expired"} {
		invite := model.ServiceInvitation{
			ServiceID: f.service.ID, RemoteTeamID: 601, ProjectID: f.projects["Alpha"].ID,
			ServiceEmail: fmt.Sprintf("person%d@example.invalid", i), Status: status,
		}
		if i < 3 {
			invite.TeamAssignmentStatus = &done
		}
		require.NoError(t, dbConn.Create(&invite).Error)
	}

	s := &server{
		store:           db.NewSQLStore(dbConn),
		sessions:        newSessionStore(log.New(io.Discard, "", 0)),
		cookieName:      defaultSessionCookieName,
		logger:          log.New(io.Discard, "", 0),
		onboardingCache: &onboardingIssueCache{},
		fetchIssues: func(context.Context) ([]onboardingIssueSummary, error) {
			return []onboardingIssueSummary{
				issueSummary(11, "Alpha Project"), issueSummary(12, "Bravo"), issueSummary(14, "NoTeam"),
			}, nil
		},
		fetchTeamProjects: func(_ context.Context, teamID uint) (fossa.ImportedProjects, error) {
			f.reads.Add(1)
			if teamID == 601 {
				return imported("git+github.com/alpha-org/api", "git+github.com/alpha-org/web", "git+github.com/alpha-org/gone"), nil
			}
			return imported("git+github.com/bravo/core"), nil
		},
		fetchTeamMemberCount: func(_ context.Context, teamID uint) (int, error) {
			if teamID == 601 {
				return 7, nil
			}
			return 2, nil
		},
		listOrgRepos: func(_ context.Context, org string) ([]orgRepo, error) {
			return []orgRepo{repo(org, "api", false), repo(org, "web", false), repo(org, "docs", false), repo(org, ".project", false)}, nil
		},
	}
	now := time.Now()
	s.sessions.Set(session{ID: "staff", Login: "staff-tester", Role: roleStaff, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	s.sessions.Set(session{ID: "maint", Login: "someone", Role: roleMaintainer, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	f.s = s
	return f
}

func (f *statsFixture) waitForRefresh(t *testing.T) {
	t.Helper()
	require.Eventually(t, func() bool { return !f.s.scannerRefresh.anyRefreshing() }, 10*time.Second, 10*time.Millisecond)
}

func (f *statsFixture) rows(t *testing.T) map[string]scannerStatsRow {
	t.Helper()
	resp, err := f.s.scannerStats(context.Background(), false)
	require.NoError(t, err)
	out := map[string]scannerStatsRow{}
	for _, row := range resp.Rows {
		out[row.Project] = row
	}
	return out
}

func TestScannerStatsListsOnlyProjectsWithATeamAndAnOpenIssue(t *testing.T) {
	f := statsServer(t)
	resp, err := f.s.scannerStats(context.Background(), false)
	require.NoError(t, err)
	f.waitForRefresh(t)

	require.True(t, resp.IssuesAvailable)
	var names []string
	for _, row := range resp.Rows {
		names = append(names, row.Project)
	}
	assert.Equal(t, []string{"Alpha Project", "Bravo"}, names,
		"the name comes from the issue title; closed, no-team and no-issue projects are not listed")
	row := resp.Rows[0]
	assert.Equal(t, "https://github.com/cncf/sandbox/issues/11", row.IssueURL)
	assert.Equal(t, "FOSSA", row.Service)
	assert.Equal(t, "Alpha Team", row.TeamName)
	assert.Equal(t, "https://app.fossa.com/account/settings/organization/teams/601", row.TeamURL)
}

func TestScannerStatsUsersAreAcceptedOfSent(t *testing.T) {
	f := statsServer(t)
	rows := f.rows(t)
	f.waitForRefresh(t)

	alpha := rows["Alpha Project"]
	assert.Equal(t, 3, alpha.UsersAccepted)
	assert.Equal(t, 5, alpha.UsersSent, "every state counts as sent")
	require.NotNil(t, alpha.UsersPercent)
	assert.Equal(t, 60, *alpha.UsersPercent)

	bravo := rows["Bravo"]
	assert.Equal(t, 0, bravo.UsersSent)
	assert.Nil(t, bravo.UsersPercent, "no invitations: 0/0 and no percentage")
}

func TestScannerStatsFiguresFollowTheRecordedReading(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	rows := f.rows(t)

	alpha := rows["Alpha Project"]
	require.NotNil(t, alpha.Scanned)
	assert.Equal(t, 2, *alpha.Scanned)
	require.NotNil(t, alpha.NotAdded)
	assert.Equal(t, 1, *alpha.NotAdded, "docs is not added; .project does not count")
	require.NotNil(t, alpha.PercentScanned)
	assert.Equal(t, 67, *alpha.PercentScanned)
	assert.NotNil(t, alpha.ReadAt)
	assert.False(t, alpha.Stale)
	assert.False(t, alpha.ReadFailed)

	bravo := rows["Bravo"]
	require.NotNil(t, bravo.Scanned)
	assert.Equal(t, 1, *bravo.Scanned, "no GitHub org: the unfiltered count of the team")
	assert.Nil(t, bravo.NotAdded)
	assert.Nil(t, bravo.PercentScanned)
	assert.Equal(t, reasonNoGitHubOrg, bravo.ComparisonReason)
}

// A team's members count however they joined: openGemini's five members were
// added on FOSSA by hand before maintainer-d sent invitations, so its
// invitation figures were 0/0.
func TestScannerStatsShowsTheTeamsMembersBesideTheInvitations(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	rows := f.rows(t)

	alpha := rows["Alpha Project"]
	require.NotNil(t, alpha.TeamMembers)
	assert.Equal(t, 7, *alpha.TeamMembers)
	assert.Equal(t, 3, alpha.UsersAccepted, "the invitation figures are unchanged")
	assert.Equal(t, 5, alpha.UsersSent)

	bravo := rows["Bravo"]
	require.NotNil(t, bravo.TeamMembers)
	assert.Equal(t, 2, *bravo.TeamMembers, "a team with no invitations still shows its members")
	assert.Zero(t, bravo.UsersSent)
}

func TestAFailedMemberReadKeepsTheLastCount(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)

	f.s.fetchTeamMemberCount = func(context.Context, uint) (int, error) {
		return 0, errors.New("FOSSA returned HTTP 503")
	}
	_, err := f.s.scannerStats(context.Background(), true)
	require.NoError(t, err)
	f.waitForRefresh(t)

	alpha := f.rows(t)["Alpha Project"]
	require.NotNil(t, alpha.TeamMembers, "the last good count is kept, never shown as zero")
	assert.Equal(t, 7, *alpha.TeamMembers)
}

// When the team's projects cannot be read, FOSSA is failing for the team, so its
// members are not read either and the last count stays.
func TestAFailedProjectsReadSkipsTheMemberRead(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)

	var memberReads atomic.Int32
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return fossa.ImportedProjects{}, errors.New("FOSSA returned HTTP 503")
	}
	f.s.fetchTeamMemberCount = func(context.Context, uint) (int, error) {
		memberReads.Add(1)
		return 99, nil
	}
	_, err := f.s.scannerStats(context.Background(), true)
	require.NoError(t, err)
	f.waitForRefresh(t)

	alpha := f.rows(t)["Alpha Project"]
	assert.True(t, alpha.ReadFailed)
	assert.Zero(t, memberReads.Load(), "the member count is not read when the projects read fails")
	require.NotNil(t, alpha.TeamMembers)
	assert.Equal(t, 7, *alpha.TeamMembers)
}

func TestScannerStatsListsImportedProjectsItDoesNotCount(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	rows := f.rows(t)

	alpha := rows["Alpha Project"]
	require.NotNil(t, alpha.Scanned)
	assert.Equal(t, 2, *alpha.Scanned)
	require.Len(t, alpha.Uncounted, 1)
	assert.Equal(t, "git+github.com/alpha-org/gone", alpha.Uncounted[0].Title)
	assert.Equal(t, uncountedNotInOrg, alpha.Uncounted[0].Reason)

	bravo := rows["Bravo"]
	assert.NotNil(t, bravo.Uncounted)
	assert.Empty(t, bravo.Uncounted, "without a GitHub org nothing is compared, so nothing is left out")
}

func TestScannerStatsNothingToAdd(t *testing.T) {
	f := statsServer(t)
	f.s.listOrgRepos = func(_ context.Context, org string) ([]orgRepo, error) {
		return []orgRepo{repo(org, ".project", false), repo(org, "old", true)}, nil
	}
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) { return imported(), nil }
	f.rows(t)
	f.waitForRefresh(t)
	alpha := f.rows(t)["Alpha Project"]
	require.NotNil(t, alpha.Scanned)
	assert.Equal(t, 0, *alpha.Scanned)
	require.NotNil(t, alpha.NotAdded)
	assert.Equal(t, 0, *alpha.NotAdded)
	assert.True(t, alpha.NothingToAdd)
	assert.Nil(t, alpha.PercentScanned)
}

func TestAFailedReadKeepsTheLastGoodReading(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	good := f.rows(t)["Alpha Project"]
	require.NotNil(t, good.ReadAt)

	// FOSSA goes down; a forced refresh fails.
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return fossa.ImportedProjects{}, errors.New("FOSSA returned HTTP 503: private detail")
	}
	_, err := f.s.scannerStats(context.Background(), true)
	require.NoError(t, err)
	f.waitForRefresh(t)

	after := f.rows(t)["Alpha Project"]
	require.NotNil(t, after.Scanned, "the figures are still shown, not zero")
	assert.Equal(t, *good.Scanned, *after.Scanned)
	require.NotNil(t, after.NotAdded)
	assert.Equal(t, *good.NotAdded, *after.NotAdded)
	require.NotNil(t, after.ReadAt)
	assert.True(t, good.ReadAt.Equal(*after.ReadAt), "the reading's time is unchanged by a failed read")
	assert.True(t, after.ReadFailed)
	assert.Equal(t, reasonFossaDown, after.ReadFailure)
	assert.NotContains(t, after.ReadFailure, "private", "raw error text is never kept")
}

func TestAProjectNeverReadShowsUnavailableNotZero(t *testing.T) {
	f := statsServer(t)
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return fossa.ImportedProjects{}, errors.New("down")
	}
	f.rows(t)
	f.waitForRefresh(t)
	alpha := f.rows(t)["Alpha Project"]
	assert.Nil(t, alpha.Scanned)
	assert.Nil(t, alpha.NotAdded)
	assert.Nil(t, alpha.PercentScanned)
	assert.Nil(t, alpha.ReadAt)
	assert.True(t, alpha.ReadFailed)
	assert.Equal(t, 5, alpha.UsersSent, "the users column does not depend on the service")
	assert.Equal(t, "Alpha Team", alpha.TeamName)
}

func TestReadingsAreReadAgainOnlyWhenOldOrForced(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	first := f.reads.Load()
	assert.Equal(t, int32(2), first, "both listed projects are read once")

	f.rows(t)
	f.waitForRefresh(t)
	assert.Equal(t, first, f.reads.Load(), "a reading under five minutes old is not read again")

	old := time.Now().Add(-10 * time.Minute)
	require.NoError(t, f.s.store.DB().Model(&model.ScannerReading{}).Where("project_id = ?", f.projects["Alpha"].ID).
		Update("read_at", old).Error)
	rows := f.rows(t)
	f.waitForRefresh(t)
	assert.Equal(t, first+1, f.reads.Load(), "only the old reading is read again")
	assert.False(t, rows["Alpha Project"].Stale, "ten minutes is old but not yet out of date")

	_, err := f.s.scannerStats(context.Background(), true)
	require.NoError(t, err)
	f.waitForRefresh(t)
	assert.Equal(t, first+1+2, f.reads.Load(), "a forced refresh reads every listed project")
}

func TestAFailedReadIsNotRetriedAtOnce(t *testing.T) {
	f := statsServer(t)
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		f.reads.Add(1)
		return fossa.ImportedProjects{}, errors.New("down")
	}
	f.rows(t)
	f.waitForRefresh(t)
	first := f.reads.Load()
	f.rows(t)
	f.waitForRefresh(t)
	assert.Equal(t, first, f.reads.Load(), "a page polled during an outage does not hammer the service")
	_, err := f.s.scannerStats(context.Background(), true)
	require.NoError(t, err)
	f.waitForRefresh(t)
	assert.Greater(t, f.reads.Load(), first, "a forced refresh does try again")
}

func TestOldReadingsAreMarkedOutOfDate(t *testing.T) {
	f := statsServer(t)
	f.rows(t)
	f.waitForRefresh(t)
	stale := time.Now().Add(-3 * time.Hour)
	require.NoError(t, f.s.store.DB().Model(&model.ScannerReading{}).Where("project_id = ?", f.projects["Alpha"].ID).
		Update("read_at", stale).Error)
	f.s.fetchTeamProjects = func(context.Context, uint) (fossa.ImportedProjects, error) {
		return fossa.ImportedProjects{}, errors.New("down")
	}
	alpha := f.rows(t)["Alpha Project"]
	f.waitForRefresh(t)
	assert.True(t, alpha.Stale)
	require.NotNil(t, alpha.AgeSeconds)
	assert.InDelta(t, 3*3600, *alpha.AgeSeconds, 60)
	require.NotNil(t, alpha.Scanned, "the old figures are still shown")
}

func TestScannerStatsReportsAnUnreadableIssueList(t *testing.T) {
	f := statsServer(t)
	f.s.fetchIssues = func(context.Context) ([]onboardingIssueSummary, error) { return nil, errors.New("github down") }
	resp, err := f.s.scannerStats(context.Background(), false)
	require.NoError(t, err)
	assert.False(t, resp.IssuesAvailable)
	assert.NotEmpty(t, resp.IssuesReason)
	assert.Empty(t, resp.Rows)
	assert.Zero(t, f.reads.Load(), "nothing is read without a list of projects")
}

func TestScannerStatsEndpointAccess(t *testing.T) {
	f := statsServer(t)
	get := func(method, path, sessionID string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.AddCookie(&http.Cookie{Name: f.s.cookieName, Value: sessionID})
		rec := httptest.NewRecorder()
		f.s.requireSession(http.HandlerFunc(f.s.handleScannerStats)).ServeHTTP(rec, req)
		return rec
	}
	assert.Equal(t, http.StatusForbidden, get(http.MethodGet, "/api/scanning/onboarding-stats", "maint").Code)
	assert.Equal(t, http.StatusUnauthorized, get(http.MethodGet, "/api/scanning/onboarding-stats", "nope").Code)

	rec := get(http.MethodGet, "/api/scanning/onboarding-stats", "staff")
	require.Equal(t, http.StatusOK, rec.Code)
	var resp scannerStatsResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Len(t, resp.Rows, 2)
	f.waitForRefresh(t)

	before := f.reads.Load()
	assert.Equal(t, http.StatusOK, get(http.MethodPost, "/api/scanning/onboarding-stats/refresh", "staff").Code)
	f.waitForRefresh(t)
	assert.Equal(t, before+2, f.reads.Load(), "the refresh control reads every listed project again")
	assert.Equal(t, http.StatusMethodNotAllowed, get(http.MethodDelete, "/api/scanning/onboarding-stats", "staff").Code)
}
