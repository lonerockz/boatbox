package repo

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/migrations"
	_ "github.com/sysadminsmedia/homebox/backend/pkgs/cgofreesqlite"
)

// newTestRepo builds a repo over a freshly migrated database, exercising the
// same path production uses: raw *sql.DB -> goose migrations -> ent client on
// that same DB.
func newTestClient(t *testing.T) (*ent.Client, uuid.UUID, uuid.UUID) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=foreign_keys(1)&_time_format=sqlite")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Stub of upstream's groups table, which our foreign key references.
	if _, err := db.Exec(`CREATE TABLE groups (id uuid NOT NULL PRIMARY KEY, name text)`); err != nil {
		t.Fatalf("create stub groups table: %v", err)
	}

	groupA, groupB := uuid.New(), uuid.New()
	for _, id := range []uuid.UUID{groupA, groupB} {
		if _, err := db.Exec(`INSERT INTO groups (id, name) VALUES (?, ?)`, id, "boat"); err != nil {
			t.Fatalf("insert group: %v", err)
		}
	}

	if _, err := migrations.Run(context.Background(), db, "sqlite3"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	client := ent.NewClient(ent.Driver(entsql.OpenDB("sqlite3", db)))
	t.Cleanup(func() { _ = client.Close() })

	return client, groupA, groupB
}

func newTestRepo(t *testing.T) (*QualificationsRepo, uuid.UUID, uuid.UUID) {
	t.Helper()
	client, groupA, groupB := newTestClient(t)
	return NewQualificationsRepo(client), groupA, groupB
}

func TestCreateAndGetAll(t *testing.T) {
	r, groupA, _ := newTestRepo(t)
	ctx := context.Background()

	created, err := r.Create(ctx, groupA, QualificationCreate{
		Name:        "Diesel Engine",
		Description: "Servicing and troubleshooting the main engine",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.Name != "Diesel Engine" {
		t.Fatalf("got name %q", created.Name)
	}

	all, err := r.GetAll(ctx, groupA)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(all) != 1 {
		t.Fatalf("got %d qualifications, want 1", len(all))
	}
}

// TestGroupScoping is the security-relevant test: one boat must never see
// another's data, even holding a valid ID.
func TestGroupScoping(t *testing.T) {
	r, groupA, groupB := newTestRepo(t)
	ctx := context.Background()

	mine, err := r.Create(ctx, groupA, QualificationCreate{Name: "Rigging"})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := r.Create(ctx, groupB, QualificationCreate{Name: "Medical"}); err != nil {
		t.Fatalf("Create for other group: %v", err)
	}

	// Listing is scoped.
	all, err := r.GetAll(ctx, groupA)
	if err != nil {
		t.Fatalf("GetAll: %v", err)
	}
	if len(all) != 1 || all[0].Name != "Rigging" {
		t.Fatalf("group A sees %+v, want only Rigging", all)
	}

	// A known ID from another group must not be readable.
	if _, err := r.Get(ctx, groupB, mine.ID); err == nil {
		t.Fatal("group B read group A's qualification by ID")
	}

	// Nor deletable.
	affected, err := r.Delete(ctx, groupB, mine.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if affected != 0 {
		t.Fatalf("group B deleted %d of group A's rows", affected)
	}
}

// TestDuplicateNameRejected covers the unique index: two "Diesel Engine" rows
// on one boat would silently split task assignments.
func TestDuplicateNameRejected(t *testing.T) {
	r, groupA, groupB := newTestRepo(t)
	ctx := context.Background()

	if _, err := r.Create(ctx, groupA, QualificationCreate{Name: "Helm"}); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	if _, err := r.Create(ctx, groupA, QualificationCreate{Name: "Helm"}); err == nil {
		t.Fatal("expected duplicate name within a group to be rejected")
	}

	// The same name on a different boat is fine.
	if _, err := r.Create(ctx, groupB, QualificationCreate{Name: "Helm"}); err != nil {
		t.Fatalf("same name in another group should be allowed: %v", err)
	}
}
