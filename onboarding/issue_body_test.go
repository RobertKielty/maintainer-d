package onboarding

import "testing"

func TestDotProjectChecklistState(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"ticked", "- [x] Create or ensure your [`.project` repo](https://x) is up to date", ChecklistTicked},
		{"ticked upper", "- [X] Create or ensure your `.project` repo", ChecklistTicked},
		{"unticked", "- [ ] Create or ensure your [`.project` repo](https://x) is up to date", ChecklistUnticked},
		{"other items ignored", "- [x] Add the project to DevStats\n- [ ] Review the IP policy", ChecklistMissing},
		{"empty", "", ChecklistMissing},
		{"first match wins", "- [ ] your `.project` repo\n- [x] other `.project` repo item", ChecklistUnticked},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DotProjectChecklistState(tt.body); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReferencedIssueNumber(t *testing.T) {
	if n, ok := ReferencedIssueNumber("# Welcome\n\nref: #477\n\ntext"); !ok || n != 477 {
		t.Fatalf("got %d %v", n, ok)
	}
	if _, ok := ReferencedIssueNumber("see #477 for details"); ok {
		t.Fatal("expected no match without a ref line")
	}
}

func TestApplicationGitHubOrg(t *testing.T) {
	body := "### Project summary\n\nhttps://github.com/not-this/one\n\n" +
		"### Org repo URL (provide if all repos under the org are in scope of the application)\n\nhttps://github.com/agentregistry-dev/\n\n" +
		"### Project repo URL in scope of application\n\nhttps://github.com/other-org/agentregistry\n"
	if got := ApplicationGitHubOrg(body); got != "agentregistry-dev" {
		t.Fatalf("got %q", got)
	}
	fallback := "### Org repo URL (x)\n\n_No response_\n\n### Project repo URL in scope of application\n\nhttps://github.com/some-org/repo\n"
	if got := ApplicationGitHubOrg(fallback); got != "some-org" {
		t.Fatalf("fallback got %q", got)
	}
	if got := ApplicationGitHubOrg("### Website URL\n\nhttps://example.com"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}
