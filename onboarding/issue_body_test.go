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
