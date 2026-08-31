package service

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
)

func TestCompleteDrawsDownStock(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "replace impeller")
	impeller := uuid.New()
	stock.quantities[impeller] = 3

	result, err := svc.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		PartsUsed: []repo.TaskPartUsed{{EntityID: impeller, Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if len(result.StockWarnings) != 0 {
		t.Fatalf("unexpected warnings: %v", result.StockWarnings)
	}
	if got := stock.quantities[impeller]; got != 2 {
		t.Fatalf("stock = %v, want 2", got)
	}
}

// The crew used something nobody planned for. It must still be recorded and
// drawn down.
func TestCompleteRecordsUnplannedParts(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "replace impeller")
	planned, unplanned := uuid.New(), uuid.New()
	stock.quantities[planned] = 2
	stock.quantities[unplanned] = 4

	if err := svc.tasks.SetPartRequirements(ctx, group, job.ID, []repo.TaskPartRequirementSet{
		{EntityID: planned, Quantity: 1},
	}); err != nil {
		t.Fatalf("SetPartRequirements: %v", err)
	}

	result, err := svc.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		PartsUsed: []repo.TaskPartUsed{
			{EntityID: planned, Quantity: 1},
			{EntityID: unplanned, Quantity: 2}, // gasket nobody predicted
		},
	})
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}

	used, err := svc.tasks.PartsUsed(ctx, group, result.Completion.ID)
	if err != nil {
		t.Fatalf("PartsUsed: %v", err)
	}
	if len(used) != 2 {
		t.Fatalf("got %d usage rows, want 2", len(used))
	}
	if stock.quantities[unplanned] != 2 {
		t.Fatalf("unplanned stock = %v, want 2", stock.quantities[unplanned])
	}
}

// Using fewer than required is normal and must not be "corrected" to the plan.
func TestCompleteHonoursUsingFewerThanRequired(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "service seacocks")
	grease := uuid.New()
	stock.quantities[grease] = 10

	if err := svc.tasks.SetPartRequirements(ctx, group, job.ID, []repo.TaskPartRequirementSet{
		{EntityID: grease, Quantity: 4},
	}); err != nil {
		t.Fatalf("SetPartRequirements: %v", err)
	}

	if _, err := svc.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		PartsUsed: []repo.TaskPartUsed{{EntityID: grease, Quantity: 1}},
	}); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	if got := stock.quantities[grease]; got != 9 {
		t.Fatalf("stock = %v, want 9 — only what was used should be drawn down", got)
	}
}

// Per the design decision: stock is allowed to go negative, because a negative
// count is an honest signal the inventory was wrong.
func TestCompleteAllowsNegativeStock(t *testing.T) {
	svc, stock, group := newServiceWithStock(t)
	ctx := context.Background()

	job := mkTask(t, svc, group, "replace impeller")
	impeller := uuid.New()
	stock.quantities[impeller] = 1

	if _, err := svc.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		PartsUsed: []repo.TaskPartUsed{{EntityID: impeller, Quantity: 3}},
	}); err != nil {
		t.Fatalf("Complete: %v", err)
	}

	if got := stock.quantities[impeller]; got != -2 {
		t.Fatalf("stock = %v, want -2", got)
	}
}

// failingStock fails only on Consume, to prove the record survives.
type failingStock struct{ *fakeStock }

func (failingStock) Consume(_ context.Context, _, _ uuid.UUID, _ float64) error {
	return errors.New("inventory unavailable")
}

// The ship's record must survive a stock failure; only the count is lost.
func TestCompleteKeepsRecordWhenStockFails(t *testing.T) {
	svc, _, group := newServiceWithStock(t)
	svc.stock = failingStock{newFakeStock()}
	ctx := context.Background()

	job := mkTask(t, svc, group, "replace impeller")

	result, err := svc.Complete(ctx, group, job.ID, nil, repo.TaskComplete{
		Notes:     "done",
		PartsUsed: []repo.TaskPartUsed{{EntityID: uuid.New(), Quantity: 1}},
	})
	if err != nil {
		t.Fatalf("a stock failure must not fail the completion: %v", err)
	}
	if len(result.StockWarnings) != 1 {
		t.Fatalf("the failure should be reported, got %v", result.StockWarnings)
	}

	history, err := svc.tasks.Completions(ctx, group, job.ID)
	if err != nil {
		t.Fatalf("Completions: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("the record should stand regardless, got %d entries", len(history))
	}
}
