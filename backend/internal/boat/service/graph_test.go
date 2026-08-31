package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
)

// mkTask is a terse helper: these tests care about graph shape, not task fields.
func mkTask(t *testing.T, svc *TaskService, group uuid.UUID, title string) repo.TaskOut {
	t.Helper()
	out, err := svc.Create(context.Background(), group, repo.TaskCreate{Title: title})
	if err != nil {
		t.Fatalf("create %q: %v", title, err)
	}
	return out
}

func TestDependencyRejectsSelfReference(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	a := mkTask(t, svc, group, "A")

	_, err := svc.AddDependency(ctx, group, a.ID, a.ID)
	if !errors.Is(err, ErrSelfReference) {
		t.Fatalf("error = %v, want ErrSelfReference", err)
	}
}

// TestDependencyRejectsDirectCycle: A waits for B, so B must not wait for A.
func TestDependencyRejectsDirectCycle(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	a := mkTask(t, svc, group, "A")
	b := mkTask(t, svc, group, "B")

	if _, err := svc.AddDependency(ctx, group, a.ID, b.ID); err != nil {
		t.Fatalf("A->B: %v", err)
	}

	_, err := svc.AddDependency(ctx, group, b.ID, a.ID)
	if !errors.Is(err, ErrCircularDependency) {
		t.Fatalf("error = %v, want ErrCircularDependency", err)
	}
}

// TestDependencyRejectsTransitiveCycle is the one a naive implementation misses:
// A->B->C is fine, and only closing C->A is a cycle.
func TestDependencyRejectsTransitiveCycle(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	a := mkTask(t, svc, group, "A")
	b := mkTask(t, svc, group, "B")
	c := mkTask(t, svc, group, "C")

	if _, err := svc.AddDependency(ctx, group, a.ID, b.ID); err != nil {
		t.Fatalf("A->B: %v", err)
	}
	if _, err := svc.AddDependency(ctx, group, b.ID, c.ID); err != nil {
		t.Fatalf("B->C: %v", err)
	}

	_, err := svc.AddDependency(ctx, group, c.ID, a.ID)
	if !errors.Is(err, ErrCircularDependency) {
		t.Fatalf("error = %v, want ErrCircularDependency for A->B->C->A", err)
	}
}

// A diamond is not a cycle and must be allowed: two independent prerequisites
// can share an ancestor.
func TestDependencyAllowsDiamond(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	top := mkTask(t, svc, group, "top")
	left := mkTask(t, svc, group, "left")
	right := mkTask(t, svc, group, "right")
	base := mkTask(t, svc, group, "base")

	for _, pair := range [][2]uuid.UUID{
		{top.ID, left.ID},
		{top.ID, right.ID},
		{left.ID, base.ID},
		{right.ID, base.ID},
	} {
		if _, err := svc.AddDependency(ctx, group, pair[0], pair[1]); err != nil {
			t.Fatalf("diamond edge %v: %v", pair, err)
		}
	}
}

func TestDependencyAllowsMultiplePrerequisites(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "haul out")
	for _, title := range []string{"book yard", "order antifoul", "empty lockers"} {
		pre := mkTask(t, svc, group, title)
		if _, err := svc.AddDependency(ctx, group, job.ID, pre.ID); err != nil {
			t.Fatalf("add %q: %v", title, err)
		}
	}

	deps, err := svc.tasks.Dependencies(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("Dependencies: %v", err)
	}
	if len(deps) != 3 {
		t.Fatalf("got %d prerequisites, want 3", len(deps))
	}
}

// --- parent chain -------------------------------------------------------

func TestParentRejectsSelf(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	a := mkTask(t, svc, group, "A")

	_, err := svc.Update(ctx, group, a.ID, repo.TaskUpdate{Title: "A", ParentTaskID: &a.ID})
	if !errors.Is(err, ErrSelfReference) {
		t.Fatalf("error = %v, want ErrSelfReference", err)
	}
}

// TestParentRejectsDescendant: you cannot re-parent a task under its own child.
func TestParentRejectsDescendant(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	parent := mkTask(t, svc, group, "haul out")
	child := mkTask(t, svc, group, "scrub hull")

	if _, err := svc.Update(ctx, group, child.ID, repo.TaskUpdate{
		Title: "scrub hull", ParentTaskID: &parent.ID,
	}); err != nil {
		t.Fatalf("set parent: %v", err)
	}

	_, err := svc.Update(ctx, group, parent.ID, repo.TaskUpdate{
		Title: "haul out", ParentTaskID: &child.ID,
	})
	if !errors.Is(err, ErrCircularDependency) {
		t.Fatalf("error = %v, want ErrCircularDependency", err)
	}
}

// A grandchild must not become the ancestor of its grandparent either.
func TestParentRejectsDeepDescendant(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	a := mkTask(t, svc, group, "A")
	b := mkTask(t, svc, group, "B")
	c := mkTask(t, svc, group, "C")

	if _, err := svc.Update(ctx, group, b.ID, repo.TaskUpdate{Title: "B", ParentTaskID: &a.ID}); err != nil {
		t.Fatalf("B under A: %v", err)
	}
	if _, err := svc.Update(ctx, group, c.ID, repo.TaskUpdate{Title: "C", ParentTaskID: &b.ID}); err != nil {
		t.Fatalf("C under B: %v", err)
	}

	_, err := svc.Update(ctx, group, a.ID, repo.TaskUpdate{Title: "A", ParentTaskID: &c.ID})
	if !errors.Is(err, ErrCircularDependency) {
		t.Fatalf("error = %v, want ErrCircularDependency for A under its own grandchild", err)
	}
}

// Siblings under one parent are ordinary, and re-parenting elsewhere is fine.
func TestParentAllowsSiblingsAndReparenting(t *testing.T) {
	svc, _, _, group := newService(t)
	ctx := context.Background()

	first := mkTask(t, svc, group, "haul out")
	second := mkTask(t, svc, group, "winter refit")
	x := mkTask(t, svc, group, "scrub hull")
	y := mkTask(t, svc, group, "antifoul")

	for _, id := range []uuid.UUID{x.ID, y.ID} {
		if _, err := svc.Update(ctx, group, id, repo.TaskUpdate{Title: "child", ParentTaskID: &first.ID}); err != nil {
			t.Fatalf("set parent: %v", err)
		}
	}
	if _, err := svc.Update(ctx, group, y.ID, repo.TaskUpdate{Title: "antifoul", ParentTaskID: &second.ID}); err != nil {
		t.Fatalf("reparent: %v", err)
	}

	kids, err := svc.tasks.Subtasks(ctx, group, first.ID)
	if err != nil {
		t.Fatalf("Subtasks: %v", err)
	}
	if len(kids) != 1 {
		t.Fatalf("got %d children of the first parent, want 1", len(kids))
	}
}

// reaches must terminate even on data that already contains a loop — a restored
// backup from a buggy build, or hand-edited SQL. Recursion would blow the stack.
func TestReachesTerminatesOnExistingCycle(t *testing.T) {
	a, b := uuid.New(), uuid.New()
	edges := map[uuid.UUID][]uuid.UUID{
		a: {b},
		b: {a},
	}

	done := make(chan bool, 1)
	go func() { done <- reaches(edges, a, uuid.New()) }()

	select {
	case got := <-done:
		if got {
			t.Fatal("reaches found a node that is not in the graph")
		}
	case <-timeAfterShort():
		t.Fatal("reaches did not terminate on a cyclic graph")
	}
}
