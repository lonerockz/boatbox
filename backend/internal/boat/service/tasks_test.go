package service

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/migrations"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	_ "github.com/sysadminsmedia/homebox/backend/pkgs/cgofreesqlite"
)

// fakeStock stands in for upstream's inventory so the task rules can be tested
// without standing up their ent client. Quantities default to zero, which is
// what "not aboard" looks like.
type fakeStock struct {
	quantities map[uuid.UUID]float64
	consumed   map[uuid.UUID]float64
}

func newFakeStock() *fakeStock {
	return &fakeStock{quantities: map[uuid.UUID]float64{}, consumed: map[uuid.UUID]float64{}}
}

func (f *fakeStock) QuantityOf(_ context.Context, _, entityID uuid.UUID) (float64, string, error) {
	return f.quantities[entityID], "part-" + entityID.String()[:8], nil
}

func (f *fakeStock) Consume(_ context.Context, _, entityID uuid.UUID, used float64) error {
	f.consumed[entityID] += used
	f.quantities[entityID] -= used
	return nil
}

func newService(t *testing.T) (*TaskService, *repo.QualificationsRepo, *repo.CrewQualificationsRepo, uuid.UUID) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=foreign_keys(1)&_time_format=sqlite")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	group := uuid.New()
	if _, err := db.Exec(`CREATE TABLE groups (id uuid NOT NULL PRIMARY KEY, name text)`); err != nil {
		t.Fatalf("stub groups: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO groups (id, name) VALUES (?, ?)`, group, "boat"); err != nil {
		t.Fatalf("insert group: %v", err)
	}
	if _, err := migrations.Run(context.Background(), db, "sqlite3"); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	client := ent.NewClient(ent.Driver(entsql.OpenDB("sqlite3", db)))
	t.Cleanup(func() { _ = client.Close() })

	tasks := repo.NewTasksRepo(client)
	crew := repo.NewCrewQualificationsRepo(client)
	return NewTaskService(tasks, crew, newFakeStock()), repo.NewQualificationsRepo(client), crew, group
}

// TestGateBlocksUnqualifiedAssignment is the headline rule: you cannot put the
// engine job on someone who is not signed off for it.
func TestGateBlocksUnqualifiedAssignment(t *testing.T) {
	svc, quals, _, group := newService(t)
	ctx := context.Background()

	q, err := quals.Create(ctx, group, repo.QualificationCreate{Name: "Diesel Engine"})
	if err != nil {
		t.Fatalf("Create qualification: %v", err)
	}

	unqualified := uuid.New()
	_, err = svc.Create(ctx, group, repo.TaskCreate{
		Title:                   "Replace impeller",
		AssignedUserID:          &unqualified,
		RequiredQualificationID: &q.ID,
	})
	if err == nil {
		t.Fatal("expected assignment to an unqualified crew member to be refused")
	}
	if !errors.Is(err, ErrNotQualified) {
		t.Fatalf("error = %v, want ErrNotQualified", err)
	}
}

func TestGateAllowsQualifiedAssignment(t *testing.T) {
	svc, quals, crew, group := newService(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, group, repo.QualificationCreate{Name: "Diesel Engine"})
	engineer := uuid.New()
	if _, err := crew.Grant(ctx, group, repo.CrewQualificationGrant{
		UserID: engineer, QualificationID: q.ID,
	}); err != nil {
		t.Fatalf("Grant: %v", err)
	}

	got, err := svc.Create(ctx, group, repo.TaskCreate{
		Title:                   "Replace impeller",
		AssignedUserID:          &engineer,
		RequiredQualificationID: &q.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.AssignedUserID == nil || *got.AssignedUserID != engineer {
		t.Fatal("assignment was not recorded")
	}
}

// TestGateRejectsLapsedQualification: an expired ticket must not open the gate.
func TestGateRejectsLapsedQualification(t *testing.T) {
	svc, quals, crew, group := newService(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, group, repo.QualificationCreate{Name: "Medical"})
	medic := uuid.New()
	past := time.Now().Add(-time.Hour)
	if _, err := crew.Grant(ctx, group, repo.CrewQualificationGrant{
		UserID: medic, QualificationID: q.ID, ExpiresAt: &past,
	}); err != nil {
		t.Fatalf("Grant: %v", err)
	}

	_, err := svc.Create(ctx, group, repo.TaskCreate{
		Title:                   "Restock the first aid kit",
		AssignedUserID:          &medic,
		RequiredQualificationID: &q.ID,
	})
	if !errors.Is(err, ErrNotQualified) {
		t.Fatalf("error = %v, want ErrNotQualified for a lapsed ticket", err)
	}
}

// The gate only applies when both an assignee and a requirement are present.
func TestGateIgnoresUngatedCombinations(t *testing.T) {
	svc, quals, _, group := newService(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, group, repo.QualificationCreate{Name: "Rigging"})
	someone := uuid.New()

	if _, err := svc.Create(ctx, group, repo.TaskCreate{
		Title: "Unassigned but gated", RequiredQualificationID: &q.ID,
	}); err != nil {
		t.Fatalf("unassigned task should be allowed: %v", err)
	}

	if _, err := svc.Create(ctx, group, repo.TaskCreate{
		Title: "Assigned but ungated", AssignedUserID: &someone,
	}); err != nil {
		t.Fatalf("task with no requirement should be allowed: %v", err)
	}
}

// TestGateAppliesOnUpdate: the rule must not be bypassable by creating an
// unassigned task and then editing an assignee onto it.
func TestGateAppliesOnUpdate(t *testing.T) {
	svc, quals, _, group := newService(t)
	ctx := context.Background()

	q, _ := quals.Create(ctx, group, repo.QualificationCreate{Name: "Diesel Engine"})
	created, err := svc.Create(ctx, group, repo.TaskCreate{
		Title: "Service engine", RequiredQualificationID: &q.ID,
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	unqualified := uuid.New()
	_, err = svc.Update(ctx, group, created.ID, repo.TaskUpdate{
		Title:                   "Service engine",
		AssignedUserID:          &unqualified,
		RequiredQualificationID: &q.ID,
	})
	if !errors.Is(err, ErrNotQualified) {
		t.Fatalf("error = %v, want the gate to apply on update too", err)
	}
}
