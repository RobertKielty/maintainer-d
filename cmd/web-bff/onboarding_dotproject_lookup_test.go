package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"

	"github.com/google/go-github/v55/github"
	"github.com/stretchr/testify/assert"
)

const applicationBody = "### Org repo URL (provide if all repos under the org are in scope)\n\nhttps://github.com/acme-org/\n"

// dotProjectLookupServer serves a cncf/sandbox application issue and the .project
// repos of the orgs named in repos (org -> files in the repo root).
func dotProjectLookupServer(t *testing.T, applications map[string]string, repos map[string][]string) *server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/cncf/sandbox/issues/", func(w http.ResponseWriter, r *http.Request) {
		number := strings.TrimPrefix(r.URL.Path, "/repos/cncf/sandbox/issues/")
		body, ok := applications[number]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"number":`+number+`,"body":`+jsonString(body)+`}`)
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/repos/"), "/"), "/")
		files, ok := repos[parts[0]]
		if !ok || len(parts) < 2 || parts[1] != ".project" {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if len(parts) > 2 && parts[2] == "contents" {
			entries := make([]string, 0, len(files))
			for _, f := range files {
				entries = append(entries, `{"type":"file","name":"`+f+`","path":"`+f+`"}`)
			}
			_, _ = io.WriteString(w, "["+strings.Join(entries, ",")+"]")
			return
		}
		_, _ = io.WriteString(w, `{"name":".project","default_branch":"main"}`)
	})
	client := githubTestClient(t, mux)
	return &server{
		logger:       log.New(io.Discard, "", 0),
		githubClient: func(context.Context, string) *github.Client { return client },
	}
}

func jsonString(s string) string {
	replacer := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`)
	return `"` + replacer.Replace(s) + `"`
}

func TestEnrichOnboardingIssuesFindsDotProjectAndMaintainersFile(t *testing.T) {
	s := dotProjectLookupServer(t,
		map[string]string{"477": applicationBody, "500": applicationBody, "501": "### Website URL\n\nhttps://example.com"},
		map[string][]string{"acme-org": {"README.md", "maintainers.yaml"}},
	)
	issues := []onboardingIssueSummary{
		{Number: 1, applicationIssue: 477},
		{Number: 2},
		{Number: 3, applicationIssue: 501},
		{Number: 4, applicationIssue: 999},
	}
	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)

	assert.Equal(t, "acme-org", got[0].GitHubOrg)
	assert.Equal(t, "https://github.com/acme-org/.project", got[0].DotProjectRepoURL)
	assert.Equal(t, "https://github.com/acme-org/.project/blob/main/maintainers.yaml", got[0].MaintainersFileURL)
	assert.Empty(t, got[0].LookupNote)

	assert.Contains(t, got[1].LookupNote, "ref: #N")
	assert.Empty(t, got[1].MaintainersFileURL)

	assert.Contains(t, got[2].LookupNote, "No GitHub org found")
	assert.Contains(t, got[3].LookupNote, "Could not read application issue #999")
}

func TestEnrichOnboardingIssuesReportsMissingRepoAndMissingFile(t *testing.T) {
	s := dotProjectLookupServer(t,
		map[string]string{"477": applicationBody},
		map[string][]string{},
	)
	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), []onboardingIssueSummary{{Number: 1, applicationIssue: 477}})
	assert.Equal(t, "acme-org", got[0].GitHubOrg)
	assert.Empty(t, got[0].DotProjectRepoURL)
	assert.Contains(t, got[0].LookupNote, "No .project repo")

	s = dotProjectLookupServer(t,
		map[string]string{"477": applicationBody},
		map[string][]string{"acme-org": {"project.yaml"}},
	)
	got = s.enrichOnboardingIssuesFromGitHub(context.Background(), []onboardingIssueSummary{{Number: 1, applicationIssue: 477}})
	assert.Equal(t, "https://github.com/acme-org/.project", got[0].DotProjectRepoURL)
	assert.Empty(t, got[0].MaintainersFileURL)
	assert.Contains(t, got[0].LookupNote, "no maintainers.yaml")
}
