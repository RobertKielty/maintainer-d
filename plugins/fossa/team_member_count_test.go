package fossa

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func memberCountServer(t *testing.T, status int, body string) (*httptest.Server, *string) {
	t.Helper()
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if r.Header.Get("Authorization") != "Bearer test-key" {
			http.Error(w, `{"message":"bad key"}`, http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &gotPath
}

func TestTeamMemberCountUsesTheReportedTotal(t *testing.T) {
	// FOSSA reports the team's total on every page, even when the page is short.
	srv, gotPath := memberCountServer(t, http.StatusOK,
		`{"results":[{"userId":1,"email":"a@example.invalid"}],"page":0,"pageSize":1,"totalCount":5}`)
	client := &Client{APIKey: "test-key", APIBase: srv.URL}

	got, err := client.TeamMemberCount(85950)
	if err != nil {
		t.Fatal(err)
	}
	if got != 5 {
		t.Fatalf("got %d members, want 5", got)
	}
	if *gotPath != "/teams/85950/members" {
		t.Fatalf("requested %q", *gotPath)
	}
}

func TestTeamMemberCountFallsBackToTheResults(t *testing.T) {
	srv, _ := memberCountServer(t, http.StatusOK,
		`{"results":[{"userId":1},{"userId":2},{"userId":3}]}`)
	client := &Client{APIKey: "test-key", APIBase: srv.URL}

	got, err := client.TeamMemberCount(7)
	if err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Fatalf("got %d members, want 3 when no total is reported", got)
	}
}

func TestTeamMemberCountReturnsFossaErrorsAsErrors(t *testing.T) {
	srv, _ := memberCountServer(t, http.StatusOK, `{}`)
	client := &Client{APIKey: "wrong-key", APIBase: srv.URL}

	if _, err := client.TeamMemberCount(7); err == nil {
		t.Fatal("expected an error for a refused request")
	}
}
