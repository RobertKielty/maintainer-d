package main

import (
	"context"
	"errors"

	"maintainerd/plugins/fossa"
)

// Test-mode stand-ins for FOSSA and GitHub, so the scanning report can be
// exercised without either service. They line up with the seeded FOSSA projects:
//
//	team 101, Project Fossa Full (no GitHub org): one imported repository
//	team 102, Project Fossa Partial (org project-fossa-partial): two GitHub
//	          repositories and one that is not on GitHub
//	team 103, Project Fossa Invites: FOSSA fails
//	team 104, Project Fossa Missing Email: nothing imported
func testTeamProjects(_ context.Context, teamID uint) (fossa.ImportedProjects, error) {
	entry := func(title, locator string) struct {
		Title   string `json:"title"`
		Locator string `json:"locator"`
	} {
		return struct {
			Title   string `json:"title"`
			Locator string `json:"locator"`
		}{Title: title, Locator: locator}
	}
	var out fossa.ImportedProjects
	switch teamID {
	case 101:
		out.Results = append(out.Results, entry("project-fossa-full/core", "git+github.com/project-fossa-full/core"))
	case 102:
		out.Results = append(out.Results,
			entry("project-fossa-partial/api", "git+github.com/project-fossa-partial/api$main"),
			entry("project-fossa-partial/web", "git+github.com/project-fossa-partial/web"),
			entry("internal-tool", "custom+162/internal-tool"),
		)
	case 103:
		return fossa.ImportedProjects{}, errors.New("FOSSA returned HTTP 503")
	}
	out.Page, out.PageSize, out.TotalCount = 1, len(out.Results), len(out.Results)
	return out, nil
}

// testTeamMemberCount stands in for FOSSA's team members in test mode. Its
// counts match the Microcks mock's /teams/{id}/members, which CI uses instead,
// so the scanner stats scenarios read the same in both modes. Team 103 fails,
// like its projects (whose failure means its members are never read), so the
// seeded member count is what stays shown.
func testTeamMemberCount(_ context.Context, teamID uint) (int, error) {
	switch teamID {
	case 101:
		return 2, nil
	case 102:
		return 0, nil
	case 103:
		return 0, errors.New("FOSSA returned HTTP 503")
	}
	return 0, nil
}

func testOrgRepos(_ context.Context, org string) ([]orgRepo, error) {
	if org != "project-fossa-partial" {
		return nil, nil
	}
	repo := func(name string, archived bool) orgRepo {
		return orgRepo{
			Name:     name,
			FullName: org + "/" + name,
			URL:      "https://github.com/" + org + "/" + name,
			Archived: archived,
		}
	}
	return []orgRepo{
		repo("api", false),
		repo("web", false),
		repo("docs", false),
		repo(".project", false),
		repo("legacy", true),
	}, nil
}
