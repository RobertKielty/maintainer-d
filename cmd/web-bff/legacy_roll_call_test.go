package main

import (
	"context"
	"encoding/base64"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-github/v55/github"
	"github.com/stretchr/testify/assert"
)

const holdoutCSV = `,Project,Maintainer Name,Company,Github Name,OWNERS/MAINTAINERS
Graduated,Kubernetes steering,Janet Kuo,Google,janetkuo,https://git.k8s.io/steering#members
,Kubernetes maintainers,Tim Pepper,VMware,tpepper,
Graduated,Prometheus,Alex Greenbank,Grafana,alexgreenbank,https://prometheus.io/governance/#team-members
Graduated,Linkerd,Oliver Gould,Buoyant,olix0r,https://github.com/linkerd/linkerd2/blob/main/MAINTAINERS.md
,Steering Committee,Andrew Campbell,Microsoft,campbel,
`

// holdoutServer serves the foundation CSV, counting requests, and can be told to fail.
func holdoutServer(t *testing.T, calls *atomic.Int32, fail *atomic.Bool) *server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/cncf/foundation/contents/project-maintainers.csv", func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		if fail.Load() {
			http.Error(w, `{"message":"boom"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		encoded := base64.StdEncoding.EncodeToString([]byte(holdoutCSV))
		_, _ = io.WriteString(w, `{"type":"file","encoding":"base64","content":"`+encoded+`"}`)
	})
	client := githubTestClient(t, mux)
	return &server{
		logger:       log.New(io.Discard, "", 0),
		githubClient: func(context.Context, string) *github.Client { return client },
	}
}

func TestLegacyRollCallAppliesOnlyToCSVProjects(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	s := holdoutServer(t, &calls, &fail)
	ctx := context.Background()

	assert.True(t, s.legacyRollCallApplies(ctx, "Kubernetes"))
	assert.True(t, s.legacyRollCallApplies(ctx, "Kubernetes Steering Committee"))
	assert.True(t, s.legacyRollCallApplies(ctx, "Prometheus"))
	assert.True(t, s.legacyRollCallApplies(ctx, "Linkerd"))
	assert.True(t, s.legacyRollCallApplies(ctx, "Linkerd Steering Committee"))
	assert.False(t, s.legacyRollCallApplies(ctx, "Argo"))
	assert.False(t, s.legacyRollCallApplies(ctx, "Istio: Steering Committee"))
	assert.False(t, s.legacyRollCallApplies(ctx, "Steering Committee"), "a team block's bare label is not a project name")
	assert.Equal(t, int32(1), calls.Load(), "the list is read once and cached")
}

func TestLegacyRollCallKeepsCachedListWhenRefreshFails(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	s := holdoutServer(t, &calls, &fail)
	ctx := context.Background()

	assert.True(t, s.legacyRollCallApplies(ctx, "Prometheus"))
	s.holdouts.fetchedAt = time.Now().Add(-2 * holdoutsTTL)
	fail.Store(true)
	assert.True(t, s.legacyRollCallApplies(ctx, "Prometheus"), "stale list still answers")
	assert.False(t, s.legacyRollCallApplies(ctx, "Argo"), "stale list still hides other projects")
	assert.GreaterOrEqual(t, calls.Load(), int32(2), "a refresh was attempted")
}

func TestLegacyRollCallFailsOpenWithoutAnyList(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	fail.Store(true)
	s := holdoutServer(t, &calls, &fail)

	assert.True(t, s.legacyRollCallApplies(context.Background(), "Argo"),
		"with no list at all every project keeps the section")
}
