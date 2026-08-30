package main

// boatbox: crew/task domain wiring.
//
// Everything Boatbox-specific in this package lives in this file, so the diff
// against upstream stays to a single call site in main.go plus one struct field
// in app.go.

import (
	"context"
	"strings"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/rs/zerolog/log"

	boatent "github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	boatmigrations "github.com/sysadminsmedia/homebox/backend/internal/boat/migrations"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/sys/config"
)

// setupBoatDomain runs the crew/task migrations and returns an ent client for
// the domain.
//
// The client is built on the SAME *sql.DB as the inventory client. Opening a
// second pool against one SQLite file would contend on writes (SQLITE_BUSY);
// sharing one pool avoids that and keeps both domains in a single database file
// — which is why deploy/backup.sh already covers this data with no change.
//
// Must be called AFTER the upstream migrator, since our tables carry a foreign
// key to the `groups` table it creates.
func setupBoatDomain(c *ent.Client, cfg *config.Config, dialectName string) (*boatent.Client, error) {
	driver := strings.ToLower(cfg.Database.Driver)

	applied, err := boatmigrations.Run(context.Background(), c.Sql(), driver)
	if err != nil {
		log.Error().Err(err).Msg("failed to migrate boat domain")
		return nil, err
	}

	log.Debug().
		Str("table", boatmigrations.TableName).
		Int("applied", applied).
		Msg("boat domain migrations up to date")

	return boatent.NewClient(boatent.Driver(entsql.OpenDB(dialectName, c.Sql()))), nil
}
