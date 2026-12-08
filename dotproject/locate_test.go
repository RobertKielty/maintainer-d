package dotproject

import (
	"context"
	"errors"
	"testing"
)

type locateClient struct {
	branchErr error
	files     []ListedFile
}

func (c locateClient) GetDefaultBranch(context.Context, string, string) (string, error) {
	return "main", c.branchErr
}
func (c locateClient) GetFile(context.Context, string, string, string, string) (*FetchedFile, error) {
	return nil, ErrDotProjectFileNotFound
}
func (c locateClient) ListFiles(context.Context, string, string, string, string) ([]ListedFile, error) {
	return c.files, nil
}
func (c locateClient) GetCommitSHA(context.Context, string, string, string) (string, error) {
	return "", nil
}

func TestLocate(t *testing.T) {
	ctx := context.Background()

	loc, err := Locate(ctx, locateClient{files: []ListedFile{{Path: "README.md"}, {Path: "Maintainers.YAML"}}}, "acme")
	if err != nil || !loc.RepoExists || loc.RepoURL != "https://github.com/acme/.project" ||
		loc.MaintainersURL != "https://github.com/acme/.project/blob/main/Maintainers.YAML" {
		t.Fatalf("found: %+v err=%v", loc, err)
	}

	loc, err = Locate(ctx, locateClient{files: []ListedFile{{Path: "project.yaml"}}}, "acme")
	if err != nil || !loc.RepoExists || loc.MaintainersURL != "" {
		t.Fatalf("no maintainers file: %+v err=%v", loc, err)
	}

	loc, err = Locate(ctx, locateClient{branchErr: ErrDotProjectRepoNotFound}, "acme")
	if err != nil || loc.RepoExists {
		t.Fatalf("no repo: %+v err=%v", loc, err)
	}

	if _, err = Locate(ctx, locateClient{branchErr: errors.New("boom")}, "acme"); err == nil {
		t.Fatal("expected error for non-not-found failure")
	}
	if _, err = Locate(ctx, locateClient{}, " "); err == nil {
		t.Fatal("expected error for empty org")
	}
}
