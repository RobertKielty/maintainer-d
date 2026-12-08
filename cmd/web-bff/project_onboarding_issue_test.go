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

	"github.com/google/go-github/v55/github"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maintainerd/db"
	"maintainerd/model"
)

func onboardingIssueRequest(t *testing.T, s *server, projectID uint, sessionID string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/projects/%d/onboarding-issue", projectID), nil)
	req.AddCookie(&http.Cookie{Name: s.cookieName, Value: sessionID})
	rec := httptest.NewRecorder()
	s.requireSession(http.HandlerFunc(s.handleProject)).ServeHTTP(rec, req)
	return rec
}

func TestProjectOnboardingIssueEndpoint(t *testing.T) {
	dbConn := setupPostgresTestDB(t)
	now := time.Now()
	issueURL := "https://github.com/cncf/sandbox/issues/557"

	withIssue := model.Project{Name: "With Issue", Maturity: model.Sandbox, OnboardingIssue: &issueURL}
	withoutIssue := model.Project{Name: "Without Issue", Maturity: model.Sandbox}
	require.NoError(t, dbConn.Create(&withIssue).Error)
	require.NoError(t, dbConn.Create(&withoutIssue).Error)

	var gotOwner, gotRepo string
	var gotNumber int
	commentedAt := now.Add(-time.Hour)
	s := &server{
		store:       db.NewSQLStore(dbConn),
		sessions:    newSessionStore(log.New(io.Discard, "", 0)),
		cookieName:  defaultSessionCookieName,
		logger:      log.New(io.Discard, "", 0),
		githubToken: "token-for-test",
		fetchIssueStatus: func(_ context.Context, owner, repo string, number int) (onboardingIssueStatus, error) {
			gotOwner, gotRepo, gotNumber = owner, repo, number
			return onboardingIssueStatus{
				Number: number, Title: "[PROJECT ONBOARDING] With Issue", State: "closed", Comments: 2,
				LastCommentURL: issueURL + "#issuecomment-2", LastCommentAt: &commentedAt,
			}, nil
		},
	}
	s.sessions.Set(session{ID: "staff", Login: "staff-tester", Role: roleStaff, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})
	s.sessions.Set(session{ID: "stranger", Login: "nobody", Role: roleMaintainer, CreatedAt: now, ExpiresAt: now.Add(time.Hour)})

	rec := onboardingIssueRequest(t, s, withIssue.ID, "staff")
	require.Equal(t, http.StatusOK, rec.Code)
	var status onboardingIssueStatus
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&status))
	assert.Equal(t, issueURL, status.URL)
	assert.Equal(t, "closed", status.State)
	assert.Equal(t, 2, status.Comments)
	assert.Equal(t, issueURL+"#issuecomment-2", status.LastCommentURL)
	assert.Equal(t, "cncf", gotOwner)
	assert.Equal(t, "sandbox", gotRepo)
	assert.Equal(t, 557, gotNumber)

	assert.Equal(t, http.StatusNoContent, onboardingIssueRequest(t, s, withoutIssue.ID, "staff").Code)
	assert.Equal(t, http.StatusForbidden, onboardingIssueRequest(t, s, withIssue.ID, "stranger").Code)
	assert.Equal(t, http.StatusNotFound, onboardingIssueRequest(t, s, 9999, "staff").Code)

	s.fetchIssueStatus = func(context.Context, string, string, int) (onboardingIssueStatus, error) {
		return onboardingIssueStatus{}, errors.New("github is down")
	}
	assert.Equal(t, http.StatusBadGateway, onboardingIssueRequest(t, s, withIssue.ID, "staff").Code)
}

func TestFetchIssueStatusFromGitHubFindsTheLastComment(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/cncf/sandbox/issues/557", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"number":557,"title":"[PROJECT ONBOARDING] agentregistry","state":"open","comments":7}`)
	})
	var gotPage, gotPerPage string
	mux.HandleFunc("/repos/cncf/sandbox/issues/557/comments", func(w http.ResponseWriter, r *http.Request) {
		gotPage, gotPerPage = r.URL.Query().Get("page"), r.URL.Query().Get("per_page")
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `[{"html_url":"https://github.com/cncf/sandbox/issues/557#issuecomment-7","created_at":"2026-12-07T10:00:00Z"}]`)
	})
	client := githubTestClient(t, mux)
	s := &server{
		logger:       log.New(io.Discard, "", 0),
		githubClient: func(context.Context, string) *github.Client { return client },
	}

	status, err := s.fetchIssueStatusFromGitHub(context.Background(), "cncf", "sandbox", 557)
	require.NoError(t, err)
	assert.Equal(t, "open", status.State)
	assert.Equal(t, "[PROJECT ONBOARDING] agentregistry", status.Title)
	assert.Equal(t, "https://github.com/cncf/sandbox/issues/557#issuecomment-7", status.LastCommentURL)
	require.NotNil(t, status.LastCommentAt)
	assert.Equal(t, "7", gotPage)
	assert.Equal(t, "1", gotPerPage)
}
