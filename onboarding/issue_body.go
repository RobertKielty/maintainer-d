package onboarding

import (
	"regexp"
	"strconv"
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
	issueRefPattern      = regexp.MustCompile(`(?m)^ref:\s*#(\d+)\s*$`)
	githubOrgPattern     = regexp.MustCompile(`(?i)https?://(?:www\.)?github\.com/([A-Za-z0-9][A-Za-z0-9_.-]*)`)
)

// applicationOrgHeadings are the sandbox application form sections that hold
// a project's GitHub org, in order of preference.
var applicationOrgHeadings = []string{
	"org repo url",
	"project repo url",
}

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

// ReferencedIssueNumber returns the issue number from the "ref: #N" line that
// links an onboarding issue to the sandbox application it came from.
func ReferencedIssueNumber(body string) (int, bool) {
	match := issueRefPattern.FindStringSubmatch(body)
	if match == nil {
		return 0, false
	}
	number, err := strconv.Atoi(match[1])
	if err != nil || number <= 0 {
		return 0, false
	}
	return number, true
}

// ApplicationGitHubOrg extracts the project's GitHub org from a sandbox
// application issue body. It prefers the "Org repo URL" section and falls back
// to "Project repo URL in scope of application".
func ApplicationGitHubOrg(body string) string {
	sections := applicationSections(body)
	for _, heading := range applicationOrgHeadings {
		for name, content := range sections {
			if !strings.HasPrefix(name, heading) {
				continue
			}
			if match := githubOrgPattern.FindStringSubmatch(content); match != nil {
				return match[1]
			}
		}
	}
	return ""
}

// applicationSections splits a form-style issue body into lower-cased
// "### Heading" names and their content.
func applicationSections(body string) map[string]string {
	sections := make(map[string]string)
	current := ""
	var content strings.Builder
	flush := func() {
		if current != "" {
			sections[current] = content.String()
		}
		content.Reset()
	}
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(line, "### ") {
			flush()
			current = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "### ")))
			continue
		}
		content.WriteString(line)
		content.WriteString("\n")
	}
	flush()
	return sections
}
