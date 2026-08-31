package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/task"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/taskcompletion"
)

// TaskCompletionOut is a record of work done.
type TaskCompletionOut struct {
	ID                uuid.UUID  `json:"id"`
	TaskID            uuid.UUID  `json:"taskId"`
	CompletedByUserID *uuid.UUID `json:"completedByUserId"`
	CompletedAt       time.Time  `json:"completedAt"`
	Notes             string     `json:"notes"`
}

// TaskPartUsed is one line of "what we actually used".
type TaskPartUsed struct {
	EntityID uuid.UUID `json:"entityId" validate:"required"`
	Quantity float64   `json:"quantity"`
}

// TaskComplete is the payload for finishing a task.
type TaskComplete struct {
	Notes string `json:"notes" validate:"max=2500"`

	// PartsUsed is what was actually consumed, which the crew confirms at
	// completion time. The UI pre-fills it from the task's requirements, but it
	// is deliberately free to disagree with them: they may use fewer, more, or
	// something nobody anticipated.
	PartsUsed []TaskPartUsed `json:"partsUsed"`
	// CompletedAt allows logging work done earlier — offline on passage, the
	// entry often gets made after the fact. Defaults to now when nil.
	CompletedAt *time.Time `json:"completedAt"`
}

func mapCompletion(c *ent.TaskCompletion) TaskCompletionOut {
	return TaskCompletionOut{
		ID:                c.ID,
		TaskID:            c.TaskID,
		CompletedByUserID: c.CompletedByUserID,
		CompletedAt:       c.CompletedAt,
		Notes:             c.Notes,
	}
}

// Complete marks a task done and records who did it.
//
// Both writes happen in one transaction: a completion record without the status
// change (or the reverse) would leave the work list lying about what is
// outstanding.
func (r *TasksRepo) Complete(
	ctx context.Context,
	groupID, taskID uuid.UUID,
	userID *uuid.UUID,
	data TaskComplete,
) (TaskCompletionOut, error) {
	// Scope first: never mutate by ID without proving ownership.
	if _, err := r.Get(ctx, groupID, taskID); err != nil {
		return TaskCompletionOut{}, err
	}

	completedAt := time.Now()
	if data.CompletedAt != nil {
		completedAt = *data.CompletedAt
	}

	tx, err := r.db.Tx(ctx)
	if err != nil {
		return TaskCompletionOut{}, err
	}

	row, err := tx.TaskCompletion.Create().
		SetGroupID(groupID).
		SetTaskID(taskID).
		SetNillableCompletedByUserID(userID).
		SetCompletedAt(completedAt).
		SetNotes(data.Notes).
		Save(ctx)
	if err != nil {
		return TaskCompletionOut{}, rollback(tx, err)
	}

	// Usage rows join the same transaction as the completion and the status
	// flip. A completion whose parts list went missing would understate what the
	// job consumed, and the stock would never be reconciled.
	for _, part := range data.PartsUsed {
		if part.Quantity == 0 {
			continue // "considered it, used none" is not a record worth keeping
		}
		if err := tx.TaskPartUsage.Create().
			SetGroupID(groupID).
			SetTaskCompletionID(row.ID).
			SetEntityID(part.EntityID).
			SetQuantity(part.Quantity).
			Exec(ctx); err != nil {
			return TaskCompletionOut{}, rollback(tx, err)
		}
	}

	if err := tx.Task.UpdateOneID(taskID).
		SetStatus(task.StatusDone).
		SetCompletedAt(completedAt).
		Exec(ctx); err != nil {
		return TaskCompletionOut{}, rollback(tx, err)
	}

	if err := tx.Commit(); err != nil {
		return TaskCompletionOut{}, err
	}
	return mapCompletion(row), nil
}

// Completions returns the history for one task, newest first.
func (r *TasksRepo) Completions(ctx context.Context, groupID, taskID uuid.UUID) ([]TaskCompletionOut, error) {
	rows, err := r.db.TaskCompletion.Query().
		Where(
			taskcompletion.GroupID(groupID),
			taskcompletion.TaskID(taskID),
		).
		Order(ent.Desc(taskcompletion.FieldCompletedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]TaskCompletionOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapCompletion(row))
	}
	return out, nil
}

// rollback discards the transaction, preserving the original error. A failed
// rollback is wrapped in rather than replacing the cause — the cause is what
// the operator needs to see.
func rollback(tx *ent.Tx, err error) error {
	if rerr := tx.Rollback(); rerr != nil {
		return fmt.Errorf("%w (rollback failed: %w)", err, rerr)
	}
	return err
}
