package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
)

// CompletionResult is a finished task plus whatever went wrong afterwards.
type CompletionResult struct {
	Completion repo.TaskCompletionOut `json:"completion"`

	// StockWarnings names parts whose inventory count could not be adjusted.
	// The work is recorded regardless; only the count is wrong, and a human can
	// correct that. Reported rather than swallowed.
	StockWarnings []string `json:"stockWarnings,omitempty"`
}

// Complete finishes a task, records what was used, and draws that down from
// inventory.
//
// Ordering is deliberate. The completion, its usage rows and the status change
// all commit together inside the repository transaction. Stock is adjusted
// AFTER that commit, because the Boatbox and inventory ent clients cannot share
// one transaction.
//
// That means a failure between the two leaves the ship's record correct and the
// stock count wrong — which is the right way round. Losing the count is
// recoverable by a stocktake; losing the record of work that was done is not.
//
// Note this never checks whether the task was blocked. Blocked is advisory: the
// crew improvised, or the count was wrong, and the record must be able to say so.
func (s *TaskService) Complete(
	ctx context.Context,
	groupID, taskID uuid.UUID,
	userID *uuid.UUID,
	data repo.TaskComplete,
) (CompletionResult, error) {
	completion, err := s.tasks.Complete(ctx, groupID, taskID, userID, data)
	if err != nil {
		return CompletionResult{}, err
	}

	result := CompletionResult{Completion: completion}

	for _, part := range data.PartsUsed {
		if part.Quantity == 0 {
			continue
		}
		// May take the count negative, deliberately: that is an honest signal
		// the inventory was wrong rather than a state to hide. See
		// repo.StockRepo.Consume.
		if err := s.stock.Consume(ctx, groupID, part.EntityID, part.Quantity); err != nil {
			result.StockWarnings = append(result.StockWarnings,
				fmt.Sprintf("could not adjust stock for part %s: %v", part.EntityID, err))
		}
	}

	return result, nil
}
