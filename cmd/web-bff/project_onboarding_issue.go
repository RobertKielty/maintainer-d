package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/go-github/v55/github"

	"maintainerd/db"
	"maintainerd/model"
)

// onboardingIssueStatus is what the project header shows about a project's
// onboarding issue: its title, whether it is open or closed, and a link to the
// most recent comment.
type onboardingIssueStatus struct {
	URL            string     `json:"url"`
	Number         int        `json:"number"`
	Title          string     `json:"title"`
	State          string     `json:"state"`
	Comments       int        `json:"comments"`
	LastCommentURL string     `json:"lastCommentUrl,omitempty"`
	LastCommentAt  *time.Time `json:"lastCommentAt,omitempty"`
}

// handleProjectOnboardingIssue serves GET /api/projects/{id}/onboarding-issue.
// It answers 204 when the project has no onboarding issue recorded.
func (s *server) handleProjectOnboardingIssue(w http.ResponseWriter, r *http.Request) {
	session := sessionFromContext(r.Context())
	if session == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := parseProjectSubresourceID(r.URL.Path, "/onboarding-issue")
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
		s.logger.Printf("web-bff: onboarding issue project lookup id=%d err=%v", id, err)
		http.Error(w, "failed to load project", http.StatusInternalServerError)
		return
	}
	issueURL := onboardingIssueURL(project)
	if issueURL == "" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	owner, repo, number, err := parseGitHubIssueURL(issueURL)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	if s.githubToken == "" && !s.testMode {
		http.Error(w, "github api token not configured", http.StatusInternalServerError)
		return
	}
	fetch := s.fetchIssueStatus
	if fetch == nil {
		fetch = s.fetchIssueStatusFromGitHub
	}
	status, err := fetch(r.Context(), owner, repo, number)
	if err != nil {
		s.logger.Printf("web-bff: onboarding issue fetch project=%d issue=%s/%s#%d err=%v", id, owner, repo, number, err)
		http.Error(w, "failed to fetch onboarding issue", http.StatusBadGateway)
		return
	}
	status.URL = issueURL
	w.Header().Set(headerContentType, contentTypeJSON)
	if err := json.NewEncoder(w).Encode(status); err != nil {
		s.logger.Printf("web-bff: onboarding issue encode error: %v", err)
	}
}

func onboardingIssueURL(project *model.Project) string {
	if project == nil || project.OnboardingIssue == nil {
		return ""
	}
	return strings.TrimSpace(*project.OnboardingIssue)
}

// fetchIssueStatusFromGitHub reads the issue and, when it has comments, the
// newest one. Comments list oldest first, so the last comment is the page
// numbered by the comment count when one comment is returned per page.
func (s *server) fetchIssueStatusFromGitHub(ctx context.Context, owner, repo string, number int) (onboardingIssueStatus, error) {
	client := s.githubClientForToken(ctx, s.githubToken)
	issue, _, err := client.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return onboardingIssueStatus{}, err
	}
	status := onboardingIssueStatus{
		Number:   issue.GetNumber(),
		Title:    issue.GetTitle(),
		State:    issue.GetState(),
		Comments: issue.GetComments(),
	}
	if status.Comments > 0 {
		comments, _, err := client.Issues.ListComments(ctx, owner, repo, number, &github.IssueListCommentsOptions{
			ListOptions: github.ListOptions{Page: status.Comments, PerPage: 1},
		})
		if err != nil {
			return onboardingIssueStatus{}, err
		}
		if len(comments) > 0 {
			status.LastCommentURL = comments[len(comments)-1].GetHTMLURL()
			if created := comments[len(comments)-1].GetCreatedAt(); !created.IsZero() {
				at := created.Time
				status.LastCommentAt = &at
			}
		}
	}
	return status, nil
}
