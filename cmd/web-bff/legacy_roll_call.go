package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/go-github/v55/github"

	"maintainerd/holdouts"
)

// holdoutsTTL is how long the foundation's holdout list is reused before it is
// read again.
const holdoutsTTL = 6 * time.Hour

type holdoutCache struct {
	mu        sync.Mutex
	fetchedAt time.Time
	blocks    []holdouts.Block
}

// legacyRollCallApplies reports whether a project keeps the legacy roll call:
// true only for the projects in the foundation's project-maintainers.csv, the
// ones that have not adopted a .project repo. When the list cannot be read and
// none is cached, it answers true so no project loses the section by accident.
func (s *server) legacyRollCallApplies(ctx context.Context, projectName string) bool {
	if s.isLegacyRollCall != nil {
		return s.isLegacyRollCall(ctx, projectName)
	}
	blocks, err := s.holdoutBlocks(ctx)
	if err != nil {
		s.logger.Printf("web-bff: legacy roll call holdout list unavailable, showing the section: %v", err)
		return true
	}
	return holdouts.Matches(blocks, projectName)
}

func (s *server) holdoutBlocks(ctx context.Context) ([]holdouts.Block, error) {
	cache := &s.holdouts
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if len(cache.blocks) > 0 && time.Since(cache.fetchedAt) < holdoutsTTL {
		return cache.blocks, nil
	}
	blocks, err := s.fetchHoldoutBlocksFromGitHub(ctx)
	if err != nil {
		if len(cache.blocks) > 0 {
			s.logger.Printf("web-bff: holdout list refresh failed, using the cached list: %v", err)
			return cache.blocks, nil
		}
		return nil, err
	}
	cache.blocks = blocks
	cache.fetchedAt = time.Now()
	return blocks, nil
}

func (s *server) fetchHoldoutBlocksFromGitHub(ctx context.Context) ([]holdouts.Block, error) {
	client := s.githubClientForToken(ctx, s.githubToken)
	file, _, _, err := client.Repositories.GetContents(ctx, holdouts.Owner, holdouts.Repo, holdouts.Path,
		&github.RepositoryContentGetOptions{Ref: holdouts.Ref})
	if err != nil {
		return nil, fmt.Errorf("read %s/%s %s: %w", holdouts.Owner, holdouts.Repo, holdouts.Path, err)
	}
	if file == nil {
		return nil, fmt.Errorf("%s is not a file", holdouts.Path)
	}
	body, err := file.GetContent()
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", holdouts.Path, err)
	}
	return holdouts.Parse(strings.NewReader(body))
}
