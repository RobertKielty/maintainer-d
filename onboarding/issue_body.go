package onboarding

import (
	"regexp"
	"strings"
)

// DotProjectChecklist state values reported by DotProjectChecklistState.
const (
	ChecklistTicked   = "ticked"
	ChecklistUnticked = "unticked"
	ChecklistMissing  = "missing"
)

var (
	checklistLinePattern = regexp.MustCompile(`^\s*[-*]\s+\[([ xX])\]\s+(.*)$`)
)

// DotProjectChecklistState reports whether an onboarding issue body carries the
// ".project repo" checklist item and whether staff have ticked it.
func DotProjectChecklistState(body string) string {
	for _, line := range strings.Split(body, "\n") {
		match := checklistLinePattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		text := strings.ToLower(match[2])
		if !strings.Contains(text, ".project") || !strings.Contains(text, "repo") {
			continue
		}
		if strings.EqualFold(match[1], "x") {
			return ChecklistTicked
		}
		return ChecklistUnticked
	}
	return ChecklistMissing
}
