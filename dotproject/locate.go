package dotproject

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Location is where a project's .project repo and maintainers file live.
type Location struct {
	Org           string
	RepoExists    bool
	RepoURL       string
	DefaultBranch string
	// MaintainersURL is the GitHub blob URL of the maintainers file; empty when
	// the repo has none.
	MaintainersURL string
}

// Locate checks whether org has a .project repo and, if so, finds its
// maintainers file. A missing repo is not an error: RepoExists is false.
func Locate(ctx context.Context, client RepositoryClient, org string) (Location, error) {
	org = strings.TrimSpace(org)
	if client == nil {
		return Location{}, errors.New("repository client is required")
	}
	if org == "" {
		return Location{}, errors.New("github org is required")
	}
	loc := Location{Org: org}
	branch, err := client.GetDefaultBranch(ctx, org, DefaultRepoName)
	if err != nil {
		if errors.Is(err, ErrDotProjectRepoNotFound) {
			return loc, nil
		}
		return Location{}, fmt.Errorf("get default branch for %s/%s: %w", org, DefaultRepoName, err)
	}
	loc.RepoExists = true
	loc.RepoURL = repoRef(org)
	loc.DefaultBranch = branch
	files, err := client.ListFiles(ctx, org, DefaultRepoName, branch, "")
	if err != nil {
		return Location{}, fmt.Errorf("list %s/%s root: %w", org, DefaultRepoName, err)
	}
	for _, file := range files {
		path := strings.TrimSpace(file.Path)
		if strings.EqualFold(path, maintainersFileName) {
			loc.MaintainersURL = blobRef(org, branch, path)
			break
		}
	}
	return loc, nil
}
