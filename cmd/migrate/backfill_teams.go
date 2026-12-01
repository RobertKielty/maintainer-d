package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"maintainerd/db"
	"maintainerd/dotproject"
	"maintainerd/model"

	"gorm.io/gorm"
)

const (
	legacyLinkTable          = "maintainer_projects"
	legacyEmeritusTeamName   = "maintainer-d emeritus"
	deprecatedStatusColumn   = "maintainer_status"
	legacyStatusActive       = "active"
	legacyStatusEmeritus     = "emeritus"
	backfillLogPrefix        = "project-teams backfill:"
	backfillUnmatchedLogSize = 20
)

// backfillSummary counts what one backfill run produced, for the Job log.
type backfillSummary struct {
	AdoptedProjects   int
	UnadoptedProjects int
	DotProjectTeams   int
	LegacyTeams       int
	Memberships       int
	DroppedLinks      int
	UnmatchedHandles  int
}

type legacyLink struct {
	ProjectID    uint
	MaintainerID uint
	Status       *string
	JoinedAt     *time.Time
}

// backfillProjectTeams moves the old flat maintainer_projects links into
// project teams, then drops the old table and the deprecated
// maintainers.maintainer_status column. It runs only while
// maintainer_projects still exists, and everything happens in one
// transaction, so a failed run leaves the old schema intact and a re-run
// after success is a no-op.
//
//   - Adopted projects (a cached .project maintainers file that parses with at
//     least one managed team) get dot-project teams rebuilt from that file,
//     matching members to maintainers by GitHub handle. Handles with no
//     maintainer row are skipped; the next dot-project-sync creates them.
//   - Every other project gets a managed "maintainer-d" team from its Active
//     (or blank) links and an unmanaged "maintainer-d emeritus" team from its
//     Emeritus links. Retired and Archived links are not carried over.
func backfillProjectTeams(store *db.SQLStore) (backfillSummary, bool, error) {
	summary := backfillSummary{}
	conn := store.DB()
	if !conn.Migrator().HasTable(legacyLinkTable) {
		return summary, false, nil
	}

	err := conn.Transaction(func(tx *gorm.DB) error {
		maintainerByHandle, err := loadMaintainerIDsByHandle(tx)
		if err != nil {
			return err
		}
		bodies, err := loadCachedMaintainerBodies(tx)
		if err != nil {
			return err
		}
		links, err := loadLegacyLinks(tx)
		if err != nil {
			return err
		}

		var projectIDs []uint
		if err := tx.Model(&model.Project{}).Order("id").Pluck("id", &projectIDs).Error; err != nil {
			return fmt.Errorf("list projects: %w", err)
		}

		unmatched := []string{}
		for _, projectID := range projectIDs {
			if teams, ok := adoptedTeams(bodies[projectID]); ok {
				input := make([]db.TeamWithMemberIDs, 0, len(teams))
				for _, team := range teams {
					entry := db.TeamWithMemberIDs{Name: team.Name, Managed: team.Managed}
					for _, member := range team.Members {
						maintainerID, found := maintainerByHandle[member.Handle]
						if !found {
							summary.UnmatchedHandles++
							if len(unmatched) < backfillUnmatchedLogSize {
								unmatched = append(unmatched, fmt.Sprintf("project %d: %s", projectID, member.Handle))
							}
							continue
						}
						entry.MemberIDs = append(entry.MemberIDs, maintainerID)
						summary.Memberships++
					}
					input = append(input, entry)
				}
				if err := store.ReplaceDotProjectTeams(tx, projectID, input); err != nil {
					return fmt.Errorf("project %d: replace dot-project teams: %w", projectID, err)
				}
				summary.AdoptedProjects++
				summary.DotProjectTeams += len(input)
				continue
			}

			created, memberships, dropped, err := createLegacyTeams(tx, projectID, links[projectID])
			if err != nil {
				return fmt.Errorf("project %d: legacy teams: %w", projectID, err)
			}
			summary.UnadoptedProjects++
			summary.LegacyTeams += created
			summary.Memberships += memberships
			summary.DroppedLinks += dropped
		}
		if len(unmatched) > 0 {
			log.Printf("%s %d .project handles have no maintainer row yet (first %d): %s",
				backfillLogPrefix, summary.UnmatchedHandles, len(unmatched), strings.Join(unmatched, ", "))
		}

		if err := tx.Migrator().DropTable(legacyLinkTable); err != nil {
			return fmt.Errorf("drop %s: %w", legacyLinkTable, err)
		}
		if tx.Migrator().HasColumn(&model.Maintainer{}, deprecatedStatusColumn) {
			if err := tx.Migrator().DropColumn(&model.Maintainer{}, deprecatedStatusColumn); err != nil {
				return fmt.Errorf("drop maintainers.%s: %w", deprecatedStatusColumn, err)
			}
		}
		return nil
	})
	if err != nil {
		return backfillSummary{}, false, err
	}
	return summary, true, nil
}

// adoptedTeams parses a cached maintainers file with the same parser sync
// uses; a project counts as adopted only when it has at least one managed
// team, so migration and sync agree on which projects carry dot-project
// teams.
func adoptedTeams(body *string) ([]dotproject.ParsedTeam, bool) {
	if body == nil || strings.TrimSpace(*body) == "" {
		return nil, false
	}
	teams, status, _ := dotproject.ParseMaintainerTeams(*body)
	if status != dotproject.ParseStatusParsed {
		return nil, false
	}
	return teams, true
}

func createLegacyTeams(tx *gorm.DB, projectID uint, links []legacyLink) (int, int, int, error) {
	var active, emeritus []legacyLink
	dropped := 0
	for _, link := range links {
		status := ""
		if link.Status != nil {
			status = strings.ToLower(strings.TrimSpace(*link.Status))
		}
		switch status {
		case "", legacyStatusActive:
			active = append(active, link)
		case legacyStatusEmeritus:
			emeritus = append(emeritus, link)
		default:
			dropped++
		}
	}

	created, memberships := 0, 0
	unmanaged := false
	for _, group := range []struct {
		name    string
		managed *bool
		links   []legacyLink
	}{
		{name: model.LegacyTeamName, managed: nil, links: active},
		{name: legacyEmeritusTeamName, managed: &unmanaged, links: emeritus},
	} {
		if len(group.links) == 0 {
			continue
		}
		team := model.ProjectTeam{
			ProjectID: projectID,
			Name:      group.name,
			Managed:   group.managed,
			Source:    model.TeamSourceMaintainerD,
		}
		if err := tx.Create(&team).Error; err != nil {
			return 0, 0, 0, err
		}
		created++
		for _, link := range group.links {
			row := model.ProjectTeamMaintainer{ProjectTeamID: team.ID, MaintainerID: link.MaintainerID}
			if link.JoinedAt != nil && !link.JoinedAt.IsZero() {
				row.JoinedAt = *link.JoinedAt
			}
			if err := tx.Create(&row).Error; err != nil {
				return 0, 0, 0, err
			}
			memberships++
		}
	}
	return created, memberships, dropped, nil
}

func loadMaintainerIDsByHandle(tx *gorm.DB) (map[string]uint, error) {
	var rows []struct {
		ID            uint
		GitHubAccount string
	}
	if err := tx.Model(&model.Maintainer{}).Select("id", "git_hub_account").Order("id").Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load maintainers: %w", err)
	}
	byHandle := make(map[string]uint, len(rows))
	for _, row := range rows {
		handle := dotproject.NormalizeGitHubHandle(row.GitHubAccount)
		if handle == "" {
			continue
		}
		if _, taken := byHandle[handle]; !taken {
			byHandle[handle] = row.ID
		}
	}
	return byHandle, nil
}

func loadCachedMaintainerBodies(tx *gorm.DB) (map[uint]*string, error) {
	var states []model.DotProjectSyncState
	if err := tx.Select("project_id", "maintainers_file_body").Find(&states).Error; err != nil {
		return nil, fmt.Errorf("load dot-project sync states: %w", err)
	}
	bodies := make(map[uint]*string, len(states))
	for _, state := range states {
		bodies[state.ProjectID] = state.MaintainersFileBody
	}
	return bodies, nil
}

func loadLegacyLinks(tx *gorm.DB) (map[uint][]legacyLink, error) {
	statusColumn := "NULL"
	if tx.Migrator().HasColumn(legacyLinkTable, "status") {
		statusColumn = "mp.status"
	}
	var rows []legacyLink
	query := fmt.Sprintf(`SELECT mp.project_id, mp.maintainer_id, %s AS status, mp.joined_at
		FROM %s mp
		JOIN maintainers m ON m.id = mp.maintainer_id AND m.deleted_at IS NULL
		ORDER BY mp.project_id, mp.maintainer_id`, statusColumn, legacyLinkTable)
	if err := tx.Raw(query).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("load %s: %w", legacyLinkTable, err)
	}
	byProject := make(map[uint][]legacyLink)
	for _, row := range rows {
		byProject[row.ProjectID] = append(byProject[row.ProjectID], row)
	}
	return byProject, nil
}

func logBackfillSummary(summary backfillSummary) {
	log.Printf("%s adopted projects=%d (dot-project teams=%d), unadopted projects=%d (legacy teams=%d), memberships=%d, retired/archived links dropped=%d, unmatched .project handles=%d; dropped %s and maintainers.%s",
		backfillLogPrefix, summary.AdoptedProjects, summary.DotProjectTeams, summary.UnadoptedProjects, summary.LegacyTeams,
		summary.Memberships, summary.DroppedLinks, summary.UnmatchedHandles, legacyLinkTable, deprecatedStatusColumn)
}
