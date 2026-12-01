package db

import (
	"fmt"

	"maintainerd/model"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// OpenGorm opens a gorm DB connection using the specified driver and DSN.
// driver: "sqlite" or "postgres"
// dsn: sqlite file path or Postgres DSN.
func OpenGorm(driver, dsn string, cfg *gorm.Config) (*gorm.DB, error) {
	var conn *gorm.DB
	var err error
	switch driver {
	case "", "sqlite":
		if dsn == "" {
			return nil, fmt.Errorf("sqlite requires a db path")
		}
		conn, err = gorm.Open(sqlite.Open(dsn), cfg)
	case "postgres":
		if dsn == "" {
			return nil, fmt.Errorf("postgres requires a DSN")
		}
		conn, err = gorm.Open(postgres.Open(dsn), cfg)
	default:
		return nil, fmt.Errorf("unsupported db driver: %s", driver)
	}
	if err != nil {
		return nil, err
	}

	// Pin ProjectTeamMaintainer as the explicit join model for
	// ProjectTeam.Maintainers so GORM does not parse a second, implicit join
	// schema for "project_team_maintainers" that could win in AutoMigrate and
	// drop columns such as JoinedAt.
	if err := conn.SetupJoinTable(&model.ProjectTeam{}, "Maintainers", &model.ProjectTeamMaintainer{}); err != nil {
		return nil, fmt.Errorf("setup join table project_team->maintainers: %w", err)
	}

	return conn, nil
}
