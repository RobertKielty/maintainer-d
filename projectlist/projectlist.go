// Package projectlist reads the CNCF project list that staff keep in the
// maintainer-manager repository. It records, for each project, the GitHub org
// that holds the project after onboarding, which is where its .project repo is.
package projectlist

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

const (
	// Owner, Repo, Path and Ref locate the file in github.com/cncf/maintainer-manager.
	Owner = "cncf"
	Repo  = "maintainer-manager"
	Path  = "maintainers/projects.csv"
	Ref   = "main"
)

// Entry is one project in the list.
type Entry struct {
	Project   string
	GitHubOrg string
}

// Parse reads the list. Columns are found by their header names, so extra or
// reordered columns do not matter.
func Parse(r io.Reader) ([]Entry, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read project list: %w", err)
	}
	if len(rows) == 0 {
		return nil, errors.New("project list is empty")
	}
	projectCol, orgCol := -1, -1
	for i, name := range rows[0] {
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "project":
			projectCol = i
		case "github_org":
			orgCol = i
		}
	}
	if projectCol < 0 || orgCol < 0 {
		return nil, errors.New("project list has no project and github_org columns")
	}
	var entries []Entry
	for _, row := range rows[1:] {
		if len(row) <= projectCol || len(row) <= orgCol {
			continue
		}
		project := strings.TrimSpace(row[projectCol])
		if project == "" {
			continue
		}
		entries = append(entries, Entry{Project: project, GitHubOrg: strings.TrimSpace(row[orgCol])})
	}
	if len(entries) == 0 {
		return nil, errors.New("project list has no projects")
	}
	return entries, nil
}

// Lookup returns the org listed for a project. Names match when they are equal
// after all whitespace is removed and case is ignored; hyphens count. A row with
// a blank org is treated as if the project were not listed.
func Lookup(entries []Entry, projectName string) (string, bool) {
	key := normalize(projectName)
	if key == "" {
		return "", false
	}
	for _, entry := range entries {
		if normalize(entry.Project) == key && entry.GitHubOrg != "" {
			return entry.GitHubOrg, true
		}
	}
	return "", false
}

func normalize(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !unicode.IsSpace(r) {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}
