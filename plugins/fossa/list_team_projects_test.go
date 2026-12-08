package fossa

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// teamProjectsServer serves /teams/{id}/projects in pages of the size asked for,
// from total generated projects, counting requests.
func teamProjectsServer(t *testing.T, total int, requests *int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests++
		if r.Header.Get("Authorization") != "Bearer test-key" {
			http.Error(w, `{"message":"bad key"}`, http.StatusUnauthorized)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
		if page < 1 || size < 1 || size > 50 {
			http.Error(w, `{"message":"bad paging"}`, http.StatusBadRequest)
			return
		}
		var items []string
		for i := (page - 1) * size; i < page*size && i < total; i++ {
			items = append(items, fmt.Sprintf(`{"title":"org/repo-%03d","locator":"git+github.com/org/repo-%03d"}`, i, i))
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"results":[%s],"pageSize":%d,"page":%d,"totalCount":%d}`, strings.Join(items, ","), size, page, total)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestListTeamProjectsReadsEveryPage(t *testing.T) {
	var requests int
	srv := teamProjectsServer(t, 120, &requests)
	client := &Client{APIKey: "test-key", APIBase: srv.URL}

	got, err := client.ListTeamProjects(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 120 || got.TotalCount != 120 {
		t.Fatalf("got %d results, total %d; want 120 of each", len(got.Results), got.TotalCount)
	}
	if got.Results[0].Title != "org/repo-000" || got.Results[119].Title != "org/repo-119" {
		t.Fatalf("results out of order: %q ... %q", got.Results[0].Title, got.Results[119].Title)
	}
	if requests != 3 {
		t.Fatalf("made %d requests, want 3 pages of 50", requests)
	}
}

func TestListTeamProjectsEmptyTeam(t *testing.T) {
	var requests int
	srv := teamProjectsServer(t, 0, &requests)
	client := &Client{APIKey: "test-key", APIBase: srv.URL}

	got, err := client.ListTeamProjects(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Results) != 0 || got.TotalCount != 0 || requests != 1 {
		t.Fatalf("empty team: %+v after %d requests", got, requests)
	}
}

func TestListTeamProjectsReturnsFossaErrorsAsErrors(t *testing.T) {
	var requests int
	srv := teamProjectsServer(t, 5, &requests)
	client := &Client{APIKey: "wrong-key", APIBase: srv.URL}

	got, err := client.ListTeamProjects(7)
	if err == nil {
		t.Fatalf("a 401 must be an error, got %+v", got)
	}
	if !strings.Contains(err.Error(), "401") || !strings.Contains(err.Error(), "bad key") {
		t.Fatalf("error should carry the status and FOSSA's message: %v", err)
	}
	if len(got.Results) != 0 {
		t.Fatal("no results should come back with an error")
	}
}

func TestListTeamProjectsRejectsAnIncompleteList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "1" {
			fmt.Fprint(w, `{"results":[{"title":"a","locator":"git+github.com/o/a"}],"pageSize":50,"page":1,"totalCount":3}`)
			return
		}
		fmt.Fprint(w, `{"results":[],"pageSize":50,"page":2,"totalCount":3}`)
	}))
	t.Cleanup(srv.Close)
	client := &Client{APIKey: "k", APIBase: srv.URL}

	if _, err := client.ListTeamProjects(7); err == nil || !strings.Contains(err.Error(), "reported 3") {
		t.Fatalf("a short list must be an error, got %v", err)
	}
}
