// Package migrations holds the Boatbox crew/task domain's goose migrations.
//
// These are tracked in a SEPARATE goose version table ("boat_db_version") from
// upstream's, which is the crux of the whole isolation design: upstream applies
// goose.Up without WithAllowMissing(), so if our timestamped migrations were
// interleaved with theirs, an upstream release adding a migration with an older
// timestamp than ours would fail to apply. Two independent sequences cannot
// collide.
//
// Mirrors the shape of internal/data/migrations/migrations.go deliberately, so
// the two read alike.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"

	"github.com/sysadminsmedia/homebox/backend/internal/sys/config"
)

// TableName is the Boatbox domain's own goose version table.
//
// This is the keystone of the isolated-module design. Upstream runs goose.Up
// WITHOUT WithAllowMissing(), so a single shared sequence would break the moment
// an upstream release shipped a migration timestamped earlier than one of ours.
// Two independent version tables cannot collide.
const TableName = "boat_db_version"

//go:embed all:postgres
var postgresFiles embed.FS

//go:embed all:sqlite3
var sqliteFiles embed.FS

// Migrations returns the embedded migration files for the given SQL dialect.
func Migrations(dialect string) (embed.FS, error) {
	switch dialect {
	case config.DriverPostgres:
		return postgresFiles, nil
	case config.DriverSqlite3:
		return sqliteFiles, nil
	default:
		return embed.FS{}, fmt.Errorf("unknown sql dialect: %s", dialect)
	}
}

// Run applies the Boatbox domain migrations against its own version table.
//
// It uses goose's Provider API rather than the package-level goose.Up that
// upstream uses. That is not a style preference — the global API is unusable
// here for two reasons:
//
//  1. goose keeps a PROCESS-GLOBAL registry of Go-based migrations, and
//     upstream registers several (e.g. 20241226183416_sync_children.go). A
//     global goose.Up against our own version table picked those up and tried
//     to replay them into our empty sequence, failing with "no such table:
//     items" — renamed to entities long ago. WithDisableGlobalRegistry(true)
//     is what shuts that off.
//  2. SetTableName/SetBaseFS/SetDialect are global mutable state. A Provider
//     owns its configuration, so nothing leaks in either direction.
//
// Must run AFTER the upstream migrator: our tables reference `groups`.
func Run(ctx context.Context, db *sql.DB, driver string) (int, error) {
	migrationsFs, err := Migrations(driver)
	if err != nil {
		return 0, fmt.Errorf("failed to get boat migrations for %s: %w", driver, err)
	}

	// The embedded FS is rooted above the per-dialect directories; the provider
	// wants the directory holding the .sql files themselves.
	dialectFs, err := fs.Sub(migrationsFs, driver)
	if err != nil {
		return 0, fmt.Errorf("failed to open boat migrations for %s: %w", driver, err)
	}

	dialect, err := gooseDialect(driver)
	if err != nil {
		return 0, err
	}

	provider, err := goose.NewProvider(dialect, db, dialectFs,
		goose.WithTableName(TableName),
		goose.WithDisableGlobalRegistry(true), // upstream's Go migrations are not ours to run
	)
	if err != nil {
		return 0, fmt.Errorf("failed to create boat migration provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to migrate boat domain: %w", err)
	}
	return len(results), nil
}

// gooseDialect maps our configured driver onto a goose dialect.
func gooseDialect(driver string) (goose.Dialect, error) {
	switch driver {
	case config.DriverPostgres:
		return goose.DialectPostgres, nil
	case config.DriverSqlite3, "sqlite":
		return goose.DialectSQLite3, nil
	default:
		return "", fmt.Errorf("unsupported database driver for boat migrations: %s", driver)
	}
}
