package main

import (
	"flag"
	"fmt"
	"log"
	"strings"
	"time"

	"maintainerd/db"
	"maintainerd/dotproject"
	"maintainerd/geo"
	"maintainerd/model"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

func main() {
	dbPath := flag.String("db", "testdata/maintainerd_test.db", "Path to SQLite database file")
	dbDriver := flag.String("driver", "sqlite", "Database driver: sqlite or postgres")
	dbDSN := flag.String("dsn", "", "Postgres DSN (required when driver=postgres)")
	flag.Parse()

	driver := strings.TrimSpace(*dbDriver)
	dsn := strings.TrimSpace(*dbDSN)
	if driver == "postgres" && dsn == "" {
		log.Fatal("seed: driver=postgres requires -dsn")
	}
	if driver != "postgres" && strings.TrimSpace(*dbPath) == "" {
		log.Fatal("seed: sqlite requires -db path")
	}
	if driver != "postgres" {
		dsn = *dbPath
	}

	dbConn, err := db.OpenGorm(driver, dsn, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatalf("seed: failed to open db: %v", err)
	}
	store := db.NewSQLStore(dbConn)

	if err := dbConn.AutoMigrate(
		&model.AuditLog{},
		&model.Company{},
		&model.Foundation{},
		&model.Project{},
		&model.Maintainer{},
		&model.StaffMember{},
		&model.FoundationOfficer{},
		&model.Collaborator{},
		&model.ProjectTeam{},
		&model.ProjectTeamMaintainer{},
		&model.MaintainerRefCache{},
		&model.DotProjectSyncState{},
		&model.Service{},
		&model.RemoteTeam{},
		&model.RemoteUser{},
		&model.RemoteTeamUser{},
		&model.ServiceInvitation{},
		&model.ScannerReading{},
	); err != nil {
		log.Fatalf("seed: auto-migrate failed: %v", err)
	}

	company := model.Company{Name: "Example Labs"}
	foundation := model.Foundation{Name: "CNCF"}
	if err := dbConn.FirstOrCreate(&company, model.Company{Name: company.Name}).Error; err != nil {
		log.Fatalf("seed: company insert failed: %v", err)
	}
	if err := dbConn.FirstOrCreate(&foundation, model.Foundation{Name: foundation.Name}).Error; err != nil {
		log.Fatalf("seed: foundation insert failed: %v", err)
	}

	staff := model.StaffMember{
		Name:          "Staff Tester",
		Email:         "staff.tester@example.test",
		GitHubAccount: "staff-tester",
		GitHubEmail:   "staff.tester@github.test",
		FoundationID:  &foundation.ID,
		RegisteredAt:  timePtr(time.Now()),
	}
	if err := dbConn.FirstOrCreate(&staff, model.StaffMember{GitHubAccount: staff.GitHubAccount}).Error; err != nil {
		log.Fatalf("seed: staff insert failed: %v", err)
	}

	maintainers := []model.Maintainer{
		withLocation("Madrid, Spain", model.Maintainer{
			Name:          "Antonio Example",
			Email:         "antonio.example@test.dev",
			GitHubAccount: "antonio-example",
			GitHubEmail:   "antonio@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("Portland, Oregon, USA", model.Maintainer{
			Name:          "Renee Sample",
			Email:         "renee.sample@example.dev",
			GitHubAccount: "renee-sample",
			GitHubEmail:   "renee@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("London, UK", model.Maintainer{
			Name:          "Alex Example",
			Email:         "alex@example.dev",
			GitHubAccount: "alex-example",
			GitHubEmail:   "alex@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("São Paulo, Brazil", model.Maintainer{
			Name:          "Diego Placeholder",
			Email:         "diego.placeholder@test.dev",
			GitHubAccount: "diego-placeholder",
			GitHubEmail:   "diego@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("Tokyo, Japan", model.Maintainer{
			Name:          "Jun Example",
			Email:         "jun.example@test.dev",
			GitHubAccount: "jun-example",
			GitHubEmail:   "jun@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("Bengaluru, India", model.Maintainer{
			Name:          "Priya Demo",
			Email:         "priya.demo@test.dev",
			GitHubAccount: "priya-demo",
			GitHubEmail:   "priya@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		withLocation("Yerevan, Armenia", model.Maintainer{
			Name:          "Sam NoEmail",
			Email:         "EMAIL_MISSING",
			GitHubAccount: "sam-noemail",
			GitHubEmail:   "sam@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
		// Quinn Former is only on Project Fossa Partial's unmanaged emeritus
		// team, so the FOSSA section lists them as not eligible for invites
		// for that reason alone.
		withLocation("Dublin, Ireland", model.Maintainer{
			Name:          "Quinn Former",
			Email:         "quinn.former@example.dev",
			GitHubAccount: "quinn-former",
			GitHubEmail:   "quinn@example.dev",
			CompanyID:     &company.ID,
			RegisteredAt:  timePtr(time.Now()),
		}),
	}

	for i := range maintainers {
		if err := dbConn.FirstOrCreate(&maintainers[i], model.Maintainer{GitHubAccount: maintainers[i].GitHubAccount}).Error; err != nil {
			log.Fatalf("seed: maintainer insert failed: %v", err)
		}
	}

	atlasSyncedAt := timePtr(time.Now())

	projects := []model.Project{
		{
			Name:                      "Project Atlas",
			Maturity:                  model.Graduated,
			GitHubOrg:                 "project-atlas",
			DotProjectRepoRef:         "https://github.com/project-atlas/.project",
			DotProjectProjectRef:      "https://github.com/project-atlas/.project/blob/main/project.yaml",
			DotProjectMaintainerRef:   "https://github.com/project-atlas/.project/blob/main/MAINTAINERS.yaml",
			DotProjectSecurityRef:     "https://github.com/project-atlas/.project/blob/main/SECURITY.md",
			DotProjectContributingRef: "https://github.com/project-atlas/.project/blob/main/CONTRIBUTING.md",
			DotProjectGovernanceRef:   "https://github.com/project-atlas/.project/blob/main/GOVERNANCE.md",
			DotProjectSchemaVersion:   "1.0.0",
			DotProjectMaintainerCount: uintPtr(7),
			DotProjectLastSyncedAt:    atlasSyncedAt,
			DotProjectAdoptionStatus:  "adopted",
			// The test-mode web-bff serves status for this issue without GitHub.
			OnboardingIssue: strPtr("https://github.com/cncf/sandbox/issues/101"),
		},
		{Name: "Project Beacon", Maturity: model.Incubating, DotProjectAdoptionStatus: "not_found"},
		{Name: "Project Comet", Maturity: model.Sandbox},
		{Name: "Project Fossa Full", Maturity: model.Sandbox, OnboardingIssue: strPtr("https://github.com/cncf/sandbox/issues/201")},
		// Project Fossa Partial is adopted so the FOSSA section has project
		// teams to show and filter by; the other FOSSA projects stay on
		// legacy teams so both paths are covered.
		{
			Name:                     "Project Fossa Partial",
			Maturity:                 model.Sandbox,
			OnboardingIssue:          strPtr("https://github.com/cncf/sandbox/issues/202"),
			GitHubOrg:                "project-fossa-partial",
			DotProjectRepoRef:        "https://github.com/project-fossa-partial/.project",
			DotProjectMaintainerRef:  "https://github.com/project-fossa-partial/.project/blob/main/MAINTAINERS.yaml",
			DotProjectSchemaVersion:  "1.0.0",
			DotProjectLastSyncedAt:   atlasSyncedAt,
			DotProjectAdoptionStatus: "adopted",
		},
		{Name: "Project Fossa Invites", Maturity: model.Sandbox, OnboardingIssue: strPtr("https://github.com/cncf/sandbox/issues/203")},
		{Name: "Project Fossa Missing Email", Maturity: model.Sandbox, OnboardingIssue: strPtr("https://github.com/cncf/sandbox/issues/204")},
		{Name: "Project Snyk", Maturity: model.Sandbox},
		{Name: "Project No License", Maturity: model.Sandbox},
		// Project Ember has a cached .project maintainers file but no
		// dot-project teams yet (as when a sync stops on an auto-add error
		// before it persists teams), so it is still unadopted: its roster is
		// its legacy team, its file can be diffed against that roster, and
		// the file's unknown handles can still be added as maintainers.
		{
			Name:                     "Project Ember",
			Maturity:                 model.Sandbox,
			GitHubOrg:                "project-ember",
			DotProjectRepoRef:        "https://github.com/project-ember/.project",
			DotProjectMaintainerRef:  "https://github.com/project-ember/.project/blob/main/MAINTAINERS.yaml",
			DotProjectSchemaVersion:  "1.0.0",
			DotProjectAdoptionStatus: "partial",
		},
	}

	for i := range projects {
		if err := dbConn.FirstOrCreate(&projects[i], model.Project{Name: projects[i].Name}).Error; err != nil {
			log.Fatalf("seed: project insert failed: %v", err)
		}
	}

	// Project Atlas (projects[0]) is adopted: its teams come from its
	// .project maintainers file below, not from a legacy team.
	seedLegacyTeam(store, projects[1].ID, &maintainers[0], &maintainers[3])
	seedLegacyTeam(store, projects[2].ID, &maintainers[0], &maintainers[4], &maintainers[5])
	// Antonio Example is Active on Project Atlas but Emeritus on Project Comet,
	// giving the maintainer detail page a mixed-standing example to render: he
	// leaves Comet's managed legacy team and joins an unmanaged one.
	if err := store.RemoveLegacyTeamMember(projects[2].ID, maintainers[0].ID); err != nil {
		log.Fatalf("seed: legacy team removal failed: %v", err)
	}
	managed := false
	cometEmeritus := model.ProjectTeam{
		ProjectID: projects[2].ID,
		Name:      "maintainer-d emeritus",
		Source:    model.TeamSourceMaintainerD,
		Managed:   &managed,
	}
	if err := dbConn.Omit(clause.Associations).
		Where(model.ProjectTeam{ProjectID: cometEmeritus.ProjectID, Name: cometEmeritus.Name, Source: cometEmeritus.Source}).
		FirstOrCreate(&cometEmeritus).Error; err != nil {
		log.Fatalf("seed: emeritus team insert failed: %v", err)
	}
	if err := dbConn.Omit(clause.Associations).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.ProjectTeamMaintainer{ProjectTeamID: cometEmeritus.ID, MaintainerID: maintainers[0].ID}).Error; err != nil {
		log.Fatalf("seed: emeritus team membership failed: %v", err)
	}

	fossa := model.Service{Name: "FOSSA", Description: "License compliance"}
	snyk := model.Service{Name: "Snyk", Description: "License compliance"}
	if err := dbConn.FirstOrCreate(&fossa, model.Service{Name: fossa.Name}).Error; err != nil {
		log.Fatalf("seed: service insert failed: %v", err)
	}
	if err := dbConn.FirstOrCreate(&snyk, model.Service{Name: snyk.Name}).Error; err != nil {
		log.Fatalf("seed: service insert failed: %v", err)
	}

	projectMap := map[string]*model.Project{}
	for i := range projects {
		projectMap[projects[i].Name] = &projects[i]
	}
	atlasSyncState := model.DotProjectSyncState{
		ProjectID:                projectMap["Project Atlas"].ID,
		RepoExists:               true,
		ProjectFileExists:        true,
		MaintainersFileExists:    true,
		SecurityFileExists:       true,
		ContributingFileExists:   false,
		GovernanceFileExists:     false,
		DefaultBranch:            "main",
		MaintainersFilename:      "MAINTAINERS.yaml",
		SchemaVersion:            "1.0.0",
		ImporterVersion:          "seed",
		LastCheckedAt:            atlasSyncedAt,
		ProjectFileETag:          "seed-project",
		MaintainersFileETag:      "seed-maintainers",
		SecurityFileETag:         "seed-security",
		ContributingFileETag:     "seed-contributing",
		GovernanceFileETag:       "seed-governance",
		ProjectFileBodyHash:      "seed-project-hash",
		MaintainersFileBodyHash:  "seed-maintainers-hash",
		MaintainersFileBody:      strPtr(atlasMaintainersFile),
		SecurityFileBodyHash:     "seed-security-hash",
		ContributingFileBodyHash: "seed-contributing-hash",
		GovernanceFileBodyHash:   "seed-governance-hash",
	}
	if err := dbConn.Where(model.DotProjectSyncState{ProjectID: atlasSyncState.ProjectID}).Assign(atlasSyncState).FirstOrCreate(&atlasSyncState).Error; err != nil {
		log.Fatalf("seed: dot-project sync state insert failed: %v", err)
	}
	seedDotProjectTeams(store, projectMap["Project Atlas"].ID, atlasMaintainersFile, maintainers)

	// Project Ember's file omits Alex Example, who is active on its legacy
	// team, so the dot-project roll call shows a DB-vs-file diff and a PR
	// preview; unmapped-ember has no maintainer row and can be added.
	emberSyncState := model.DotProjectSyncState{
		ProjectID:               projectMap["Project Ember"].ID,
		RepoExists:              true,
		MaintainersFileExists:   true,
		DefaultBranch:           "main",
		MaintainersFilename:     "MAINTAINERS.yaml",
		SchemaVersion:           "1.0.0",
		ImporterVersion:         "seed",
		LastCheckedAt:           atlasSyncedAt,
		MaintainersFileETag:     "seed-ember-maintainers",
		MaintainersFileBodyHash: "seed-ember-maintainers-hash",
		MaintainersFileBody:     strPtr(emberMaintainersFile),
	}
	if err := dbConn.Where(model.DotProjectSyncState{ProjectID: emberSyncState.ProjectID}).Assign(emberSyncState).FirstOrCreate(&emberSyncState).Error; err != nil {
		log.Fatalf("seed: dot-project sync state insert failed: %v", err)
	}
	seedLegacyTeam(store, projectMap["Project Ember"].ID, &maintainers[1], &maintainers[2])
	seedLegacyTeam(store, projectMap["Project Fossa Full"].ID, &maintainers[0], &maintainers[1])
	fossaPartialSyncState := model.DotProjectSyncState{
		ProjectID:               projectMap["Project Fossa Partial"].ID,
		RepoExists:              true,
		MaintainersFileExists:   true,
		DefaultBranch:           "main",
		MaintainersFilename:     "MAINTAINERS.yaml",
		SchemaVersion:           "1.0.0",
		ImporterVersion:         "seed",
		LastCheckedAt:           atlasSyncedAt,
		MaintainersFileETag:     "seed-fossa-partial-maintainers",
		MaintainersFileBodyHash: "seed-fossa-partial-maintainers-hash",
		MaintainersFileBody:     strPtr(fossaPartialMaintainersFile),
	}
	if err := dbConn.Where(model.DotProjectSyncState{ProjectID: fossaPartialSyncState.ProjectID}).Assign(fossaPartialSyncState).FirstOrCreate(&fossaPartialSyncState).Error; err != nil {
		log.Fatalf("seed: dot-project sync state insert failed: %v", err)
	}
	seedDotProjectTeams(store, projectMap["Project Fossa Partial"].ID, fossaPartialMaintainersFile, maintainers)
	seedLegacyTeam(store, projectMap["Project Fossa Invites"].ID, &maintainers[4], &maintainers[5])
	seedLegacyTeam(store, projectMap["Project Fossa Missing Email"].ID, &maintainers[6])
	seedLegacyTeam(store, projectMap["Project Snyk"].ID, &maintainers[0])
	seedLegacyTeam(store, projectMap["Project No License"].ID, &maintainers[1])

	if err := dbConn.Model(projectMap["Project Fossa Full"]).Association("Services").Append(&fossa); err != nil {
		log.Fatalf("seed: service association failed: %v", err)
	}
	if err := dbConn.Model(projectMap["Project Fossa Partial"]).Association("Services").Append(&fossa); err != nil {
		log.Fatalf("seed: service association failed: %v", err)
	}
	if err := dbConn.Model(projectMap["Project Fossa Invites"]).Association("Services").Append(&fossa); err != nil {
		log.Fatalf("seed: service association failed: %v", err)
	}
	if err := dbConn.Model(projectMap["Project Fossa Missing Email"]).Association("Services").Append(&fossa); err != nil {
		log.Fatalf("seed: service association failed: %v", err)
	}
	if err := dbConn.Model(projectMap["Project Snyk"]).Association("Services").Append(&snyk); err != nil {
		log.Fatalf("seed: service association failed: %v", err)
	}

	teamNameFull := "Project Fossa Full"
	teamNamePartial := "Project Fossa Partial"
	teamNameInvites := "Project Fossa Invites"
	teamNameMissing := "Project Fossa Missing Email"

	teams := []model.RemoteTeam{
		{ProjectID: projectMap[teamNameFull].ID, ServiceID: fossa.ID, RemoteTeamID: 101, RemoteTeamName: &teamNameFull, ProjectName: &teamNameFull},
		{ProjectID: projectMap[teamNamePartial].ID, ServiceID: fossa.ID, RemoteTeamID: 102, RemoteTeamName: &teamNamePartial, ProjectName: &teamNamePartial},
		{ProjectID: projectMap[teamNameInvites].ID, ServiceID: fossa.ID, RemoteTeamID: 103, RemoteTeamName: &teamNameInvites, ProjectName: &teamNameInvites},
		{ProjectID: projectMap[teamNameMissing].ID, ServiceID: fossa.ID, RemoteTeamID: 104, RemoteTeamName: &teamNameMissing, ProjectName: &teamNameMissing},
	}
	for i := range teams {
		if err := dbConn.Where("remote_team_id = ?", teams[i].RemoteTeamID).FirstOrCreate(&teams[i]).Error; err != nil {
			log.Fatalf("seed: service team insert failed: %v", err)
		}
	}

	remoteUsers := []model.RemoteUser{
		{ServiceID: fossa.ID, RemoteUserID: 1, ServiceEmail: maintainers[0].Email},
		{ServiceID: fossa.ID, RemoteUserID: 2, ServiceEmail: maintainers[1].GitHubEmail},
		{ServiceID: fossa.ID, RemoteUserID: 3, ServiceEmail: maintainers[2].Email},
		{ServiceID: fossa.ID, RemoteUserID: 4, ServiceEmail: maintainers[5].Email},
	}
	for i := range remoteUsers {
		if err := dbConn.Where("remote_user_id = ?", remoteUsers[i].RemoteUserID).FirstOrCreate(&remoteUsers[i]).Error; err != nil {
			log.Fatalf("seed: remote user insert failed: %v", err)
		}
	}

	serviceUserTeams := []model.RemoteTeamUser{
		{ServiceID: fossa.ID, TeamID: teams[0].ID, UserID: remoteUsers[0].ID, MaintainerID: &maintainers[0].ID},
		{ServiceID: fossa.ID, TeamID: teams[0].ID, UserID: remoteUsers[1].ID, MaintainerID: &maintainers[1].ID},
		{ServiceID: fossa.ID, TeamID: teams[2].ID, UserID: remoteUsers[3].ID, MaintainerID: &maintainers[5].ID},
	}
	for i := range serviceUserTeams {
		if err := dbConn.Where("team_id = ? AND maintainer_id = ?", serviceUserTeams[i].TeamID, serviceUserTeams[i].MaintainerID).
			FirstOrCreate(&serviceUserTeams[i]).Error; err != nil {
			log.Fatalf("seed: service user team insert failed: %v", err)
		}
	}

	now := time.Now().UTC()
	errMsg := "FOSSA check failed"
	invites := []model.ServiceInvitation{
		{
			ServiceID:     fossa.ID,
			RemoteTeamID:  teams[2].RemoteTeamID,
			ProjectID:     projectMap[teamNameInvites].ID,
			MaintainerID:  &maintainers[4].ID,
			ServiceEmail:  maintainers[4].Email,
			Status:        "pending",
			SentAt:        &now,
			LastCheckedAt: &now,
		},
		{
			ServiceID:     fossa.ID,
			RemoteTeamID:  teams[2].RemoteTeamID,
			ProjectID:     projectMap[teamNameInvites].ID,
			MaintainerID:  &maintainers[5].ID,
			ServiceEmail:  maintainers[5].Email,
			Status:        "accepted",
			LastCheckedAt: &now,
		},
		{
			ServiceID:     fossa.ID,
			RemoteTeamID:  teams[2].RemoteTeamID,
			ProjectID:     projectMap[teamNameInvites].ID,
			MaintainerID:  &maintainers[2].ID,
			ServiceEmail:  maintainers[2].Email,
			Status:        "expired",
			SentAt:        &now,
			LastCheckedAt: &now,
		},
		{
			ServiceID:     fossa.ID,
			RemoteTeamID:  teams[2].RemoteTeamID,
			ProjectID:     projectMap[teamNameInvites].ID,
			MaintainerID:  &maintainers[3].ID,
			ServiceEmail:  maintainers[3].Email,
			Status:        "error",
			LastCheckedAt: &now,
			LastError:     &errMsg,
		},
	}
	for i := range invites {
		if err := dbConn.Where("project_id = ? AND service_id = ? AND service_email = ?",
			invites[i].ProjectID, invites[i].ServiceID, invites[i].ServiceEmail).
			FirstOrCreate(&invites[i]).Error; err != nil {
			log.Fatalf("seed: service invite insert failed: %v", err)
		}
	}

	// Project Fossa Invites has an old good reading of FOSSA (3 hours ago). The
	// test-mode FOSSA stub fails for its team, so the scanner stats page shows
	// this reading, marked out of date, with the latest read failed.
	staleReadAt := now.Add(-3 * time.Hour)
	oneScanned, twoNotAdded, fourMembers := 1, 2, 4
	reading := model.ScannerReading{
		ProjectID:     projectMap[teamNameInvites].ID,
		ServiceID:     fossa.ID,
		RemoteTeamID:  teams[2].RemoteTeamID,
		ReadAt:        &staleReadAt,
		ScannedRepos:  oneScanned,
		NotAddedRepos: &twoNotAdded,
		TeamMembers:   &fourMembers,
	}
	if err := dbConn.Where("project_id = ? AND service_id = ?", reading.ProjectID, reading.ServiceID).
		FirstOrCreate(&reading).Error; err != nil {
		log.Fatalf("seed: scanner reading insert failed: %v", err)
	}

	if driver == "postgres" {
		fmt.Printf("seed: wrote test data to postgres\n")
	} else {
		fmt.Printf("seed: wrote test db to %s\n", *dbPath)
	}
}

// atlasMaintainersFile is Project Atlas's cached .project maintainers file.
// Projects name their teams however they see fit (cncf/automation#602), so it
// mixes the legacy "project-maintainers" name with upstream's "maintainers"
// scaffold name and others. A team is managed unless it says
// `managed: false`: the emeritus, emeritus-maintainers and community teams
// opt out, so their members (Alex Example on emeritus) are emeritus on Atlas.
const atlasMaintainersFile = `# Project Atlas dot-project maintainers
maintainers:
  - teams:
      - name: project-maintainers
        members:
          - antonio-example
          - unmapped-dotproject
      - name: maintainers
        members:
          - renee-sample
      - name: release-team
        members:
          - atlas-release-lead
  - teams:
      - name: emeritus
        managed: false
        members:
          - atlas-emeritus
          - alex-example
      - name: emeritus-maintainers
        managed: false
        members:
          - atlas-emeritus-maintainer
      - name: community
        managed: false
        members:
          - atlas-community-member
`

// emberMaintainersFile is Project Ember's cached .project maintainers file.
const emberMaintainersFile = `# Project Ember dot-project maintainers
maintainers:
  - teams:
      - name: maintainers
        members:
          - renee-sample
          - unmapped-ember
`

// fossaPartialMaintainersFile is Project Fossa Partial's cached .project
// maintainers file. Alex Example is on both managed teams, so the FOSSA invite
// filter shows them under either; Quinn Former is only on the unmanaged
// emeritus team, so they are not eligible for FOSSA invites.
const fossaPartialMaintainersFile = `# Project Fossa Partial dot-project maintainers
maintainers:
  - teams:
      - name: maintainers
        members:
          - antonio-example
          - renee-sample
          - alex-example
      - name: release-team
        members:
          - alex-example
          - diego-placeholder
  - teams:
      - name: emeritus
        managed: false
        members:
          - quinn-former
`

func timePtr(t time.Time) *time.Time {
	return &t
}

func uintPtr(v uint) *uint {
	return &v
}

func strPtr(s string) *string { return &s }

// withLocation sets Location, Country, and Timezone on m using the geo lookup.
func withLocation(rawLocation string, m model.Maintainer) model.Maintainer {
	m.Location = strPtr(rawLocation)
	if country, tz, ok := geo.DeriveCountryAndTimezone(rawLocation); ok {
		m.Country = strPtr(country)
		m.Timezone = strPtr(tz)
	}
	return m
}

// seedLegacyTeam puts each maintainer on the project's managed legacy team.
func seedLegacyTeam(store *db.SQLStore, projectID uint, maintainers ...*model.Maintainer) {
	for _, m := range maintainers {
		if err := store.AddLegacyTeamMember(projectID, m.ID); err != nil {
			log.Fatalf("seed: legacy team membership failed: %v", err)
		}
	}
}

// seedDotProjectTeams adopts the project: it gives the project the teams of
// its maintainers file, mapping member handles to seeded maintainers
// (case-insensitively) and skipping handles with no maintainer, as the
// dot-project sync does. This drops the project's maintainer-d teams.
func seedDotProjectTeams(store *db.SQLStore, projectID uint, body string, maintainers []model.Maintainer) {
	parsed, status, msg := dotproject.ParseMaintainerTeams(body)
	if status != dotproject.ParseStatusParsed {
		log.Fatalf("seed: parse maintainers file for project %d: %s: %s", projectID, status, msg)
	}
	byHandle := make(map[string]uint, len(maintainers))
	for _, m := range maintainers {
		byHandle[dotproject.NormalizeGitHubHandle(m.GitHubAccount)] = m.ID
	}
	teams := make([]db.TeamWithMemberIDs, 0, len(parsed))
	for _, team := range parsed {
		entry := db.TeamWithMemberIDs{Name: team.Name, Managed: team.Managed}
		for _, member := range team.Members {
			if id, ok := byHandle[dotproject.NormalizeGitHubHandle(member.Handle)]; ok {
				entry.MemberIDs = append(entry.MemberIDs, id)
			}
		}
		teams = append(teams, entry)
	}
	if err := store.ReplaceDotProjectTeams(nil, projectID, teams); err != nil {
		log.Fatalf("seed: dot-project teams failed: %v", err)
	}
}
