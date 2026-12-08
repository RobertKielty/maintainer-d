package main

import (
	"context"
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/go-github/v55/github"
	"github.com/stretchr/testify/assert"
)

// fakeGitHub serves the CNCF project list and the .project repos of some orgs.
type fakeGitHub struct {
	listCSV      string
	listFails    atomic.Bool
	listReads    atomic.Int32
	repos        map[string][]string // org -> files in the .project repo root
	failingOrgs  map[string]bool     // orgs whose repo lookup returns a server error
	applications atomic.Int32        // reads of cncf/sandbox issues; must stay zero
}

func newLookupServer(t *testing.T, g *fakeGitHub) *server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/cncf/sandbox/issues/", func(w http.ResponseWriter, _ *http.Request) {
		g.applications.Add(1)
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
	})
	mux.HandleFunc("/repos/cncf/maintainer-manager/contents/maintainers/projects.csv", func(w http.ResponseWriter, _ *http.Request) {
		g.listReads.Add(1)
		if g.listFails.Load() {
			http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		encoded := base64.StdEncoding.EncodeToString([]byte(g.listCSV))
		_, _ = io.WriteString(w, `{"type":"file","encoding":"base64","content":"`+encoded+`"}`)
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/repos/"), "/"), "/")
		org := parts[0]
		if g.failingOrgs[org] {
			http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
			return
		}
		files, ok := g.repos[org]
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

const lookupCSV = `project,project_id,project_name,github_org
OpenRL,openrl,OpenRL,openrl-dev
K2s,k2s,K2s,k2s-project
KubeRay,kuberay,KubeRay,kuberay-project
Tidewatch,tidewatch,Tidewatch,tidewatch-dev
Quillstream,quillstream,Quillstream,quillstream-io
Flaky,flaky,Flaky,flaky-org
No Org,no-org,No Org,
`

func newFakeGitHub() *fakeGitHub {
	return &fakeGitHub{
		listCSV: lookupCSV,
		repos: map[string][]string{
			"openrl-dev":      {"README.md", "maintainers.yaml"},
			"k2s-project":     {"maintainers.yaml"},
			"kuberay-project": {"Maintainers.YAML"},
			"tidewatch-dev":   {"project.yaml"},
		},
		failingOrgs: map[string]bool{"flaky-org": true},
	}
}

func TestOnboardingLookupUsesTheProjectListOrg(t *testing.T) {
	g := newFakeGitHub()
	s := newLookupServer(t, g)
	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), []onboardingIssueSummary{
		{Number: 1, ProjectName: "OpenRL"},
		{Number: 2, ProjectName: "k2s"},
		{Number: 3, ProjectName: "Kube Ray"},
	})

	assert.Equal(t, "openrl-dev", got[0].GitHubOrg)
	assert.Equal(t, orgSourceProjectList, got[0].OrgSource)
	assert.Equal(t, "https://github.com/openrl-dev/.project", got[0].DotProjectRepoURL)
	assert.Equal(t, "https://github.com/openrl-dev/.project/blob/main/maintainers.yaml", got[0].MaintainersFileURL)
	assert.Empty(t, got[0].LookupNote)

	assert.Equal(t, "k2s-project", got[1].GitHubOrg, "case is ignored")
	assert.Equal(t, "kuberay-project", got[2].GitHubOrg, "whitespace is ignored")
	assert.NotEmpty(t, got[2].MaintainersFileURL)
	assert.Zero(t, g.applications.Load(), "the sandbox application is never read")
}

func TestOnboardingLookupWaitsForUnlistedProjects(t *testing.T) {
	g := newFakeGitHub()
	// The application's org would have a repo, but only the list counts.
	g.repos["agentregistry-dev"] = []string{"maintainers.yaml"}
	s := newLookupServer(t, g)
	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), []onboardingIssueSummary{
		{Number: 1, ProjectName: "agentregistry"},
		{Number: 2, ProjectName: "Kube-Ray"},
		{Number: 3, ProjectName: "No Org"},
		{Number: 4},
	})
	for i, issue := range got {
		assert.Equal(t, noteNotListed, issue.LookupNote, "issue %d", i+1)
		assert.Empty(t, issue.GitHubOrg, "issue %d", i+1)
		assert.Empty(t, issue.OrgSource, "issue %d", i+1)
		assert.Empty(t, issue.MaintainersFileURL, "issue %d", i+1)
	}
}

func TestOnboardingLookupExplainsWhatIsMissingForAListedProject(t *testing.T) {
	g := newFakeGitHub()
	s := newLookupServer(t, g)
	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), []onboardingIssueSummary{
		{Number: 1, ProjectName: "Quillstream"},
		{Number: 2, ProjectName: "Tidewatch"},
		{Number: 3, ProjectName: "Flaky"},
		{Number: 4, ProjectName: "OpenRL"},
	})

	assert.Equal(t, "quillstream-io", got[0].GitHubOrg)
	assert.Equal(t, noteNoRepo, got[0].LookupNote)
	assert.Empty(t, got[0].DotProjectRepoURL)

	assert.Equal(t, "https://github.com/tidewatch-dev/.project", got[1].DotProjectRepoURL)
	assert.Equal(t, noteNoMaintainers, got[1].LookupNote)
	assert.Empty(t, got[1].MaintainersFileURL)

	assert.Equal(t, noteCheckFailed, got[2].LookupNote, "one failed lookup stays on its row")
	assert.Empty(t, got[2].MaintainersFileURL)

	assert.NotEmpty(t, got[3].MaintainersFileURL, "other rows still resolve")
	assert.Empty(t, got[3].LookupNote)
}

func TestOnboardingLookupReportsAnUnreadableListAndTriesAgain(t *testing.T) {
	g := newFakeGitHub()
	g.listFails.Store(true)
	s := newLookupServer(t, g)
	issues := []onboardingIssueSummary{{Number: 1, ProjectName: "OpenRL"}, {Number: 2, ProjectName: "K2s"}}

	got := s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)
	for _, issue := range got {
		assert.Equal(t, noteListUnavailable, issue.LookupNote)
		assert.Empty(t, issue.MaintainersFileURL, "Add Project stays off while the list is unavailable")
	}
	assert.Equal(t, int32(1), g.listReads.Load())

	// A failed read is not kept: the next load reads the list again and recovers.
	g.listFails.Store(false)
	got = s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)
	assert.Equal(t, int32(2), g.listReads.Load())
	assert.Empty(t, got[0].LookupNote)
	assert.NotEmpty(t, got[0].MaintainersFileURL)
}

func TestProjectListIsKeptAfterASuccessfulRead(t *testing.T) {
	g := newFakeGitHub()
	s := newLookupServer(t, g)
	issues := []onboardingIssueSummary{{Number: 1, ProjectName: "OpenRL"}}

	s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)
	s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)
	assert.Equal(t, int32(1), g.listReads.Load(), "a refresh does not read the list again")

	s.projectList.fetchedAt = s.projectList.fetchedAt.Add(-2 * projectListTTL)
	s.enrichOnboardingIssuesFromGitHub(context.Background(), issues)
	assert.Equal(t, int32(2), g.listReads.Load(), "an old copy is read again")
}
