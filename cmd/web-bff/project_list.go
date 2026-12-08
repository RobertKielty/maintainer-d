package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/go-github/v55/github"

	"maintainerd/projectlist"
)

// projectListTTL is how long a successful read of the CNCF project list is kept.
// A failed read is never kept, so the next page load tries again.
const projectListTTL = 6 * time.Hour

type projectListCache struct {
	mu        sync.Mutex
	fetchedAt time.Time
	entries   []projectlist.Entry
}

// projectListEntries returns the CNCF project list, reading it from GitHub when
// no copy younger than projectListTTL is held.
func (s *server) projectListEntries(ctx context.Context) ([]projectlist.Entry, error) {
	cache := &s.projectList
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if len(cache.entries) > 0 && time.Since(cache.fetchedAt) < projectListTTL {
		return cache.entries, nil
	}
	fetch := s.fetchProjectList
	if fetch == nil {
		fetch = s.fetchProjectListFromGitHub
	}
	entries, err := fetch(ctx)
	if err != nil {
		cache.entries = nil
		return nil, err
	}
	cache.entries = entries
	cache.fetchedAt = time.Now()
	return entries, nil
}

func (s *server) fetchProjectListFromGitHub(ctx context.Context) ([]projectlist.Entry, error) {
	client := s.githubClientForToken(ctx, s.githubToken)
	file, _, _, err := client.Repositories.GetContents(ctx, projectlist.Owner, projectlist.Repo, projectlist.Path,
		&github.RepositoryContentGetOptions{Ref: projectlist.Ref})
	if err != nil {
		return nil, fmt.Errorf("read %s/%s %s: %w", projectlist.Owner, projectlist.Repo, projectlist.Path, err)
	}
	if file == nil {
		return nil, fmt.Errorf("%s is not a file", projectlist.Path)
	}
	body, err := file.GetContent()
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", projectlist.Path, err)
	}
	return projectlist.Parse(strings.NewReader(body))
}
