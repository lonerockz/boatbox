package service

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
)

// newServiceWithStock exposes the fake so tests can set what is aboard.
func newServiceWithStock(t *testing.T) (*TaskService, *fakeStock, uuid.UUID) {
	t.Helper()
	svc, _, _, group := newService(t)
	stock := newFakeStock()
	svc.stock = stock
	return svc, stock, group
}

func TestNotBlockedWhenNothingOutstanding(t *testing.T) {
	svc, _, group := newServiceWithStock(t)
	ctx := context.Background()

	task := mkTask(t, svc, group, "wipe the chart table")

	blocked, err := svc.BlockedFor(ctx, group, task.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if blocked.Any() {
		t.Fatalf("a bare task should not be blocked, got %+v", blocked)
	}
}

func TestBlockedByUnfinishedDependency(t *testing.T) {
	svc, _, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "antifoul")
	prep := mkTask(t, svc, group, "scrub hull")
	if _, err := svc.AddDependency(ctx, group, job.ID, prep.ID); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}

	blocked, err := svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Dependencies) != 1 || blocked.Dependencies[0].Title != "scrub hull" {
		t.Fatalf("expected the prerequisite named, got %+v", blocked.Dependencies)
	}

	// Completing the prerequisite clears it.
	if _, err := svc.tasks.Complete(ctx, group, prep.ID, nil, repo.TaskComplete{}); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	blocked, err = svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Dependencies) != 0 {
		t.Fatalf("still blocked after the prerequisite was done: %+v", blocked.Dependencies)
	}
}

func TestBlockedByOpenSubtask(t *testing.T) {
	svc, _, group := newServiceWithStock(t)
	ctx := context.Background()

	parent := mkTask(t, svc, group, "winter refit")
	child := mkTask(t, svc, group, "service seacocks")
	if _, err := svc.Update(ctx, group, child.ID, repo.TaskUpdate{
		Title: "service seacocks", ParentTaskID: &parent.ID,
	}); err != nil {
		t.Fatalf("set parent: %v", err)
	}

	blocked, err := svc.BlockedFor(ctx, group, parent.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Subtasks) != 1 {
		t.Fatalf("expected one open child, got %+v", blocked.Subtasks)
	}
}

func TestBlockedByShortStock(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "replace impeller")
	impeller := uuid.New()

	if err := svc.tasks.SetPartRequirements(ctx, group, job.ID, []repo.TaskPartRequirementSet{
		{EntityID: impeller, Quantity: 2},
	}); err != nil {
		t.Fatalf("SetPartRequirements: %v", err)
	}

	// One aboard, two needed.
	stock.quantities[impeller] = 1

	blocked, err := svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Parts) != 1 {
		t.Fatalf("expected a shortage, got %+v", blocked.Parts)
	}
	if blocked.Parts[0].Required != 2 || blocked.Parts[0].Available != 1 {
		t.Fatalf("shortage should name the numbers, got %+v", blocked.Parts[0])
	}

	// Enough aboard clears it.
	stock.quantities[impeller] = 5
	blocked, err = svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Parts) != 0 {
		t.Fatalf("still short with plenty aboard: %+v", blocked.Parts)
	}
}

// All three reasons report independently — the UI shows every one, not the first.
func TestAllThreeReasonsReportedTogether(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "engine service")
	prereq := mkTask(t, svc, group, "order filters")
	child := mkTask(t, svc, group, "drain oil")
	oil := uuid.New()

	if _, err := svc.AddDependency(ctx, group, job.ID, prereq.ID); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	if _, err := svc.Update(ctx, group, child.ID, repo.TaskUpdate{Title: "drain oil", ParentTaskID: &job.ID}); err != nil {
		t.Fatalf("set parent: %v", err)
	}
	if err := svc.tasks.SetPartRequirements(ctx, group, job.ID, []repo.TaskPartRequirementSet{
		{EntityID: oil, Quantity: 5},
	}); err != nil {
		t.Fatalf("SetPartRequirements: %v", err)
	}
	stock.quantities[oil] = 0

	blocked, err := svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if len(blocked.Dependencies) != 1 || len(blocked.Subtasks) != 1 || len(blocked.Parts) != 1 {
		t.Fatalf("all three reasons should report, got %+v", blocked)
	}
}

// The headline rule: blocked is advisory. It must never prevent completion,
// because the crew may have improvised or the stock count may be wrong.
func TestBlockedNeverPreventsCompletion(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "engine service")
	prereq := mkTask(t, svc, group, "order filters")
	child := mkTask(t, svc, group, "drain oil")
	oil := uuid.New()

	if _, err := svc.AddDependency(ctx, group, job.ID, prereq.ID); err != nil {
		t.Fatalf("AddDependency: %v", err)
	}
	if _, err := svc.Update(ctx, group, child.ID, repo.TaskUpdate{Title: "drain oil", ParentTaskID: &job.ID}); err != nil {
		t.Fatalf("set parent: %v", err)
	}
	if err := svc.tasks.SetPartRequirements(ctx, group, job.ID, []repo.TaskPartRequirementSet{
		{EntityID: oil, Quantity: 5},
	}); err != nil {
		t.Fatalf("SetPartRequirements: %v", err)
	}
	stock.quantities[oil] = 0

	blocked, err := svc.BlockedFor(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("BlockedFor: %v", err)
	}
	if !blocked.Any() {
		t.Fatal("test setup failed: the task should be blocked three ways")
	}

	if _, err := svc.tasks.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		Notes: "did it anyway, borrowed oil from the tender",
	}); err != nil {
		t.Fatalf("blocked must not prevent completion: %v", err)
	}
}
