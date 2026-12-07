package main

import (
	"testing"

	"maintainerd/model"
)

// TestBuildFossaInviteCandidates_MatchesGitHubEmail guards against the
// reconciliation gap where an invite sent to a maintainer's GitHubEmail
// (see preferredMaintainerServiceEmail) could never be recognized as
// "already invited" when eligibility was only checked against Email.
func TestBuildFossaInviteCandidates_MatchesGitHubEmail(t *testing.T) {
	maintainer := model.Maintainer{
		Name:          "Ada Lovelace",
		Email:         "ada@example.com",
		GitHubEmail:   "ada@users.noreply.github.com",
		GitHubAccount: "adal",
	}
	maintainer.ID = 1

	projectStandings := map[uint]model.Standing{1: model.StandingActive}

	t.Run("pending invite recorded under GitHubEmail excludes the maintainer", func(t *testing.T) {
		pendingInviteEmails := map[string]struct{}{"ada@users.noreply.github.com": {}}
		got := buildFossaInviteCandidates([]model.Maintainer{maintainer}, projectStandings, nil, nil, pendingInviteEmails)
		if len(got) != 0 {
			t.Fatalf("expected no candidates, got %+v", got)
		}
	})

	t.Run("FOSSA team membership recorded under GitHubEmail excludes the maintainer", func(t *testing.T) {
		got := buildFossaInviteCandidates([]model.Maintainer{maintainer}, projectStandings, nil, []string{"ada@users.noreply.github.com"}, map[string]struct{}{})
		if len(got) != 0 {
			t.Fatalf("expected no candidates, got %+v", got)
		}
	})

	t.Run("no match leaves the maintainer eligible", func(t *testing.T) {
		got := buildFossaInviteCandidates([]model.Maintainer{maintainer}, projectStandings, nil, nil, map[string]struct{}{})
		if len(got) != 1 {
			t.Fatalf("expected 1 candidate, got %+v", got)
		}
	})
}

func TestBuildFossaInviteCandidates_OnlyManagedTeamMembers(t *testing.T) {
	alice := model.Maintainer{Name: "Alice Active", Email: "alice@example.org", GitHubAccount: "alice"}
	alice.ID = 1
	carol := model.Maintainer{Name: "Carol Emeritus", Email: "carol@example.org", GitHubAccount: "carol"}
	carol.ID = 2
	dana := model.Maintainer{Name: "Dana Teamless", Email: "dana@example.org", GitHubAccount: "dana"}
	dana.ID = 3

	projectStandings := map[uint]model.Standing{
		alice.ID: model.StandingActive,
		carol.ID: model.StandingEmeritus,
	}
	teamNames := map[uint][]string{alice.ID: {"maintainers", "emeritus"}}

	got := buildFossaInviteCandidates([]model.Maintainer{alice, carol, dana}, projectStandings, teamNames, nil, map[string]struct{}{})

	if len(got) != 1 {
		t.Fatalf("expected only the managed-team member as a candidate, got %+v", got)
	}
	if got[0].ID != alice.ID || got[0].GitHub != "alice" {
		t.Fatalf("expected alice as the candidate, got %+v", got[0])
	}
	if len(got[0].Teams) != 2 || got[0].Teams[0] != "maintainers" || got[0].Teams[1] != "emeritus" {
		t.Fatalf("expected a candidate on a managed and an unmanaged team to carry both names, got %v", got[0].Teams)
	}
}

func TestClassifyIneligibleMaintainers_NotOnManagedTeam(t *testing.T) {
	alice := model.Maintainer{Name: "Alice Active", Email: "alice@example.org", GitHubAccount: "alice"}
	alice.ID = 1
	carol := model.Maintainer{Name: "Carol Emeritus", Email: "carol@example.org", GitHubAccount: "carol"}
	carol.ID = 2
	erin := model.Maintainer{Name: "Erin Emailless", GitHubAccount: "erin"}
	erin.ID = 3
	dana := model.Maintainer{Name: "Dana Teamless", Email: "dana@example.org", GitHubAccount: "dana"}
	dana.ID = 4

	projectStandings := map[uint]model.Standing{
		alice.ID: model.StandingActive,
		carol.ID: model.StandingEmeritus,
		erin.ID:  model.StandingEmeritus,
	}
	teamNames := map[uint][]string{
		alice.ID: {"maintainers"},
		carol.ID: {"emeritus"},
		erin.ID:  {"emeritus"},
	}

	got := classifyIneligibleMaintainers([]model.Maintainer{alice, carol, erin, dana}, projectStandings, teamNames)

	byID := make(map[uint]fossaInviteIneligibleSummary, len(got))
	for _, entry := range got {
		byID[entry.ID] = entry
	}
	if len(got) != 3 {
		t.Fatalf("expected carol, erin and dana to be ineligible, got %+v", got)
	}
	if _, ok := byID[alice.ID]; ok {
		t.Fatalf("a managed-team member must not be listed as ineligible: %+v", byID[alice.ID])
	}
	if entry := byID[carol.ID]; entry.Reason != "Not on a managed team" || len(entry.Teams) != 1 || entry.Teams[0] != "emeritus" {
		t.Fatalf("unexpected entry for carol: %+v", entry)
	}
	if entry := byID[erin.ID]; entry.Reason != "Not on a managed team, Missing email" || len(entry.Teams) != 1 || entry.Teams[0] != "emeritus" {
		t.Fatalf("unexpected entry for erin: %+v", entry)
	}
	entry := byID[dana.ID]
	if entry.Reason != "Not on a managed team" {
		t.Fatalf("unexpected reason for dana: %q", entry.Reason)
	}
	if entry.Teams == nil || len(entry.Teams) != 0 {
		t.Fatalf("expected dana's teams to be an empty, non-nil slice, got %#v", entry.Teams)
	}
}

func TestClassifyIneligibleMaintainersFlagsMissingEmailAndManagedTeam(t *testing.T) {
	managedNoEmail := model.Maintainer{Name: "Mia Managed", Email: "", GitHubAccount: "mia"}
	managedNoEmail.ID = 1
	managedPlaceholder := model.Maintainer{Name: "Pat Placeholder", Email: "EMAIL_MISSING", GitHubAccount: "pat"}
	managedPlaceholder.ID = 2
	managedNoHandle := model.Maintainer{Name: "Nola NoHandle", Email: "nola@example.org", GitHubAccount: "GITHUB_MISSING"}
	managedNoHandle.ID = 3
	emeritusNoEmail := model.Maintainer{Name: "Eli Emeritus", Email: "", GitHubAccount: "eli"}
	emeritusNoEmail.ID = 4

	standings := map[uint]model.Standing{
		managedNoEmail.ID:     model.StandingActive,
		managedPlaceholder.ID: model.StandingActive,
		managedNoHandle.ID:    model.StandingActive,
		emeritusNoEmail.ID:    model.StandingEmeritus,
	}
	got := classifyIneligibleMaintainers([]model.Maintainer{managedNoEmail, managedPlaceholder, managedNoHandle, emeritusNoEmail}, standings, nil)

	byID := make(map[uint]fossaInviteIneligibleSummary, len(got))
	for _, entry := range got {
		byID[entry.ID] = entry
	}
	if e := byID[managedNoEmail.ID]; !e.MissingEmail || !e.OnManagedTeam {
		t.Fatalf("managed maintainer with no email must be flagged on both counts: %+v", e)
	}
	if e := byID[managedPlaceholder.ID]; !e.MissingEmail || !e.OnManagedTeam {
		t.Fatalf("the EMAIL_MISSING placeholder counts as a missing email: %+v", e)
	}
	if e := byID[managedNoHandle.ID]; e.MissingEmail || !e.OnManagedTeam {
		t.Fatalf("a managed maintainer with an email is not missing one: %+v", e)
	}
	if e := byID[emeritusNoEmail.ID]; !e.MissingEmail || e.OnManagedTeam {
		t.Fatalf("an unmanaged maintainer must not be flagged as on a managed team: %+v", e)
	}
}
