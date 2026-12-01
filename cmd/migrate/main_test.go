package main

import (
	"context"
	"sort"
	"testing"
	"time"

	"maintainerd/db"
	"maintainerd/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const adoptedMaintainersBody = `maintainers:
  - teams:
      - name: maintainers
        members:
          - alice
          - Bob
          - ghost
      - name: emeritus
        managed: false
        members:
          - carol
`

const unmanagedOnlyMaintainersBody = `maintainers:
  - teams:
      - name: emeritus
        managed: false
        members:
          - alice
`

// setupLegacyPostgresStore starts a Postgres container and recreates the
// schema as it was before project teams replaced maintainer_projects: the
// current tables plus the old link table and maintainers.maintainer_status.
func setupLegacyPostgresStore(t *testing.T) *db.SQLStore {
	t.Helper()
	testcontainers.SkipIfProviderIsNotHealthy(t)
	ctx := context.Background()
	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("maintainerd_test"),
		postgres.WithUsername("maintainerd"),
		postgres.WithPassword("maintainerd"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(60*time.Second),
		),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)

	var gormDB *gorm.DB
	var lastErr error
	for attempt := 0; attempt < 10; attempt++ {
		gormDB, lastErr = db.OpenGorm("postgres", dsn, &gorm.Config{
			Logger:                                   logger.Default.LogMode(logger.Silent),
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if lastErr != nil {
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
			continue
		}
		sqlDB, err := gormDB.DB()
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = sqlDB.PingContext(pingCtx)
			cancel()
		}
		if err == nil {
			lastErr = nil
			break
		}
		lastErr = err
		time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
	}
	require.NoError(t, lastErr)

	require.NoError(t, gormDB.AutoMigrate(
		&model.Company{},
		&model.Project{},
		&model.Maintainer{},
		&model.ProjectTeam{},
		&model.ProjectTeamMaintainer{},
		&model.DotProjectSyncState{},
	))
	require.NoError(t, gormDB.Exec(`ALTER TABLE maintainers ADD COLUMN maintainer_status text DEFAULT 'Active'`).Error)
	require.NoError(t, gormDB.Exec(`CREATE TABLE maintainer_projects (
		maintainer_id bigint NOT NULL,
		project_id bigint NOT NULL,
		status text DEFAULT 'Active',
		joined_at timestamptz,
		PRIMARY KEY (maintainer_id, project_id))`).Error)

	return db.NewSQLStore(gormDB)
}

type legacySeed struct {
	maintainers   map[string]uint
	adopted       uint
	unadopted     uint
	unmanagedOnly uint
}

var aliceJoinedAt = time.Date(2021, 3, 4, 10, 30, 0, 0, time.UTC)

func seedLegacyData(t *testing.T, store *db.SQLStore) legacySeed {
	t.Helper()
	conn := store.DB()
	seed := legacySeed{maintainers: map[string]uint{}}

	for _, account := range []string{"alice", "Bob", "carol", "dave", "erin"} {
		m := model.Maintainer{Name: account, GitHubAccount: account}
		require.NoError(t, conn.Create(&m).Error)
		seed.maintainers[account] = m.ID
	}

	newProject := func(name string) uint {
		p := model.Project{Name: name, Maturity: model.Sandbox}
		require.NoError(t, conn.Create(&p).Error)
		return p.ID
	}
	seed.adopted = newProject("adopted")
	seed.unadopted = newProject("unadopted")
	seed.unmanagedOnly = newProject("unmanaged-only")

	adoptedBody := adoptedMaintainersBody
	require.NoError(t, conn.Create(&model.DotProjectSyncState{ProjectID: seed.adopted, MaintainersFileBody: &adoptedBody}).Error)
	unmanagedBody := unmanagedOnlyMaintainersBody
	require.NoError(t, conn.Create(&model.DotProjectSyncState{ProjectID: seed.unmanagedOnly, MaintainersFileBody: &unmanagedBody}).Error)

	link := func(account string, projectID uint, status *string, joinedAt *time.Time) {
		require.NoError(t, conn.Exec(
			`INSERT INTO maintainer_projects (maintainer_id, project_id, status, joined_at) VALUES (?, ?, ?, ?)`,
			seed.maintainers[account], projectID, status, joinedAt).Error)
	}
	str := func(s string) *string { return &s }

	// Adopted: the old links are ignored in favor of the cached file.
	link("dave", seed.adopted, str("Active"), nil)
	link("alice", seed.adopted, str("Active"), nil)

	// Unadopted: links carry over by status.
	link("alice", seed.unadopted, str("Active"), &aliceJoinedAt)
	link("Bob", seed.unadopted, str("Emeritus"), nil)
	link("carol", seed.unadopted, str("Retired"), nil)
	link("dave", seed.unadopted, str("Archived"), nil)
	link("erin", seed.unadopted, nil, nil)

	// Only unmanaged teams in the file: not adopted, so links are used.
	link("dave", seed.unmanagedOnly, str("Active"), nil)

	return seed
}

type teamView struct {
	Source  string
	Managed bool
	Members []string
}

// teamsByName returns a project's live teams keyed by name, with members as
// sorted GitHub accounts.
func teamsByName(t *testing.T, conn *gorm.DB, projectID uint) map[string]teamView {
	t.Helper()
	var teams []model.ProjectTeam
	require.NoError(t, conn.Where("project_id = ?", projectID).Find(&teams).Error)
	result := map[string]teamView{}
	for _, team := range teams {
		var accounts []string
		require.NoError(t, conn.Table("project_team_maintainers ptm").
			Joins("JOIN maintainers m ON m.id = ptm.maintainer_id").
			Where("ptm.project_team_id = ?", team.ID).
			Pluck("m.git_hub_account", &accounts).Error)
		sort.Strings(accounts)
		result[team.Name] = teamView{Source: string(team.Source), Managed: team.IsManaged(), Members: accounts}
	}
	return result
}

func TestMigrateBackfill_BuildsTeamsAndDropsOldSchema(t *testing.T) {
	store := setupLegacyPostgresStore(t)
	seed := seedLegacyData(t, store)
	conn := store.DB()

	require.NoError(t, migrate(context.Background(), store))

	assert.Equal(t, map[string]teamView{
		"maintainers": {Source: "dot-project", Managed: true, Members: []string{"Bob", "alice"}},
		"emeritus":    {Source: "dot-project", Managed: false, Members: []string{"carol"}},
	}, teamsByName(t, conn, seed.adopted), "adopted project gets teams from its cached file; dave and ghost are not on it")

	assert.Equal(t, map[string]teamView{
		"maintainer-d":          {Source: "maintainer-d", Managed: true, Members: []string{"alice", "erin"}},
		"maintainer-d emeritus": {Source: "maintainer-d", Managed: false, Members: []string{"Bob"}},
	}, teamsByName(t, conn, seed.unadopted), "unadopted project keeps Active/NULL and Emeritus links; Retired/Archived dropped")

	assert.Equal(t, map[string]teamView{
		"maintainer-d": {Source: "maintainer-d", Managed: true, Members: []string{"dave"}},
	}, teamsByName(t, conn, seed.unmanagedOnly), "a file with only unmanaged teams does not adopt the project")

	var aliceRow model.ProjectTeamMaintainer
	require.NoError(t, conn.Table("project_team_maintainers ptm").
		Select("ptm.*").
		Joins("JOIN project_teams pt ON pt.id = ptm.project_team_id").
		Where("pt.project_id = ? AND pt.name = ? AND ptm.maintainer_id = ?", seed.unadopted, "maintainer-d", seed.maintainers["alice"]).
		Take(&aliceRow).Error)
	assert.True(t, aliceRow.JoinedAt.Equal(aliceJoinedAt), "alice joined_at preserved, got %s", aliceRow.JoinedAt)

	assert.False(t, conn.Migrator().HasTable("maintainer_projects"), "old link table dropped")
	assert.False(t, conn.Migrator().HasColumn(&model.Maintainer{}, "maintainer_status"), "status column dropped")
}

func TestMigrateBackfill_SecondRunChangesNothing(t *testing.T) {
	store := setupLegacyPostgresStore(t)
	seedLegacyData(t, store)
	conn := store.DB()

	require.NoError(t, migrate(context.Background(), store))

	type snapshot struct {
		TeamIDs     []uint
		Memberships []string
	}
	take := func() snapshot {
		var s snapshot
		require.NoError(t, conn.Unscoped().Model(&model.ProjectTeam{}).Order("id").Pluck("id", &s.TeamIDs).Error)
		require.NoError(t, conn.Raw(`SELECT project_team_id || ':' || maintainer_id || ':' || joined_at::text
			FROM project_team_maintainers ORDER BY project_team_id, maintainer_id`).Scan(&s.Memberships).Error)
		return s
	}
	before := take()
	require.Len(t, before.TeamIDs, 5)
	require.Len(t, before.Memberships, 7)

	require.NoError(t, migrate(context.Background(), store))

	assert.Equal(t, before, take())
}

func TestMigrateBackfill_FailedRunLeavesOldSchemaIntact(t *testing.T) {
	store := setupLegacyPostgresStore(t)
	seedLegacyData(t, store)
	conn := store.DB()

	// The emeritus legacy team is created after the adopted project's teams
	// and the unadopted project's managed team, so the failure lands mid-run.
	require.NoError(t, conn.Exec(
		`ALTER TABLE project_teams ADD CONSTRAINT chk_no_legacy_emeritus CHECK (name <> 'maintainer-d emeritus')`).Error)

	err := migrate(context.Background(), store)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "legacy teams")

	assert.True(t, conn.Migrator().HasTable("maintainer_projects"), "old link table kept")
	assert.True(t, conn.Migrator().HasColumn(&model.Maintainer{}, "maintainer_status"), "status column kept")

	var links int64
	require.NoError(t, conn.Table("maintainer_projects").Count(&links).Error)
	assert.Equal(t, int64(8), links)

	var teams, memberships int64
	require.NoError(t, conn.Unscoped().Model(&model.ProjectTeam{}).Count(&teams).Error)
	require.NoError(t, conn.Model(&model.ProjectTeamMaintainer{}).Count(&memberships).Error)
	assert.Zero(t, teams, "no project_teams rows left behind")
	assert.Zero(t, memberships, "no project_team_maintainers rows left behind")
}
