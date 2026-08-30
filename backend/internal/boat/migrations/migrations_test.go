package migrations

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "github.com/sysadminsmedia/homebox/backend/pkgs/cgofreesqlite"
)

// openTestDB gives each test its own on-disk SQLite database. A file rather
// than :memory: because foreign keys and multiple connections behave more like
// production, which is what these tests are about.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=foreign_keys(1)&_time_format=sqlite")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Our migrations reference upstream's `groups` table by foreign key. In
	// production the upstream migrator has already created it; here we stub the
	// minimum needed so the constraint can be satisfied.
	if _, err := db.Exec(`CREATE TABLE groups (id uuid NOT NULL PRIMARY KEY, name text)`); err != nil {
		t.Fatalf("create stub groups table: %v", err)
	}
	return db
}

func TestRunAppliesMigrations(t *testing.T) {
	db := openTestDB(t)

	applied, err := Run(context.Background(), db, "sqlite3")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if applied == 0 {
		t.Fatal("expected at least one migration to be applied")
	}

	var name string
	err = db.QueryRow(
		`SELECT name FROM sqlite_master WHERE type='table' AND name='qualifications'`,
	).Scan(&name)
	if err != nil {
		t.Fatalf("qualifications table not created: %v", err)
	}
}

// TestRunIsIdempotent guards the restart path: the server runs migrations on
// every boot, so a second call must be a no-op rather than an error.
func TestRunIsIdempotent(t *testing.T) {
	db := openTestDB(t)

	if _, err := Run(context.Background(), db, "sqlite3"); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	applied, err := Run(context.Background(), db, "sqlite3")
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if applied != 0 {
		t.Fatalf("second Run applied %d migrations, want 0", applied)
	}
}

// TestRunUsesOwnVersionTable is the regression test for the whole isolation
// design. Upstream applies goose.Up without WithAllowMissing(), so if our
// migrations ever shared their sequence, an upstream release with an older
// timestamp than ours would fail to apply.
func TestRunUsesOwnVersionTable(t *testing.T) {
	db := openTestDB(t)

	// Stand in for upstream's tracking table, already populated.
	if _, err := db.Exec(`CREATE TABLE goose_db_version (
		id INTEGER PRIMARY KEY, version_id INTEGER NOT NULL,
		is_applied INTEGER NOT NULL, tstamp TIMESTAMP DEFAULT (datetime('now'))
	)`); err != nil {
		t.Fatalf("create upstream version table: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO goose_db_version (version_id, is_applied) VALUES (20260512130000, 1)`,
	); err != nil {
		t.Fatalf("seed upstream version table: %v", err)
	}

	if _, err := Run(context.Background(), db, "sqlite3"); err != nil {
		t.Fatalf("Run: %v", err)
	}

	var boatRows int
	if err := db.QueryRow(`SELECT count(*) FROM ` + TableName).Scan(&boatRows); err != nil {
		t.Fatalf("boat version table missing: %v", err)
	}
	if boatRows == 0 {
		t.Fatal("boat version table is empty; migrations were tracked elsewhere")
	}

	// Upstream's sequence must be exactly as we left it.
	var upstreamRows int
	if err := db.QueryRow(`SELECT count(*) FROM goose_db_version`).Scan(&upstreamRows); err != nil {
		t.Fatalf("query upstream version table: %v", err)
	}
	if upstreamRows != 1 {
		t.Fatalf("upstream version table has %d rows, want 1 — our migrations leaked into it", upstreamRows)
	}
}

func TestRunRejectsUnknownDriver(t *testing.T) {
	db := openTestDB(t)

	if _, err := Run(context.Background(), db, "mysql"); err == nil {
		t.Fatal("expected an error for an unsupported driver")
	}
}
