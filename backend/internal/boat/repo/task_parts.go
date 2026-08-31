package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/taskpartrequirement"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/taskpartusage"
)

// TaskPartRequirementOut is a part the job is expected to need.
type TaskPartRequirementOut struct {
	ID       uuid.UUID `json:"id"`
	TaskID   uuid.UUID `json:"taskId"`
	EntityID uuid.UUID `json:"entityId"`
	Quantity float64   `json:"quantity"`

	// EntityName is filled by the caller from the inventory domain; the parts
	// table holds only the UUID, since there is no join across ent packages.
	EntityName string `json:"entityName"`
}

// TaskPartRequirementSet replaces a task's whole parts list.
type TaskPartRequirementSet struct {
	EntityID uuid.UUID `json:"entityId" validate:"required"`
	Quantity float64   `json:"quantity"`
}

// TaskPartUsageOut is what was actually consumed on one completion.
type TaskPartUsageOut struct {
	ID       uuid.UUID `json:"id"`
	EntityID uuid.UUID `json:"entityId"`
	Quantity float64   `json:"quantity"`
}

// PartRequirements returns the parts a task expects to need.
func (r *TasksRepo) PartRequirements(ctx context.Context, groupID, taskID uuid.UUID) ([]TaskPartRequirementOut, error) {
	rows, err := r.db.TaskPartRequirement.Query().
		Where(
			taskpartrequirement.GroupID(groupID),
			taskpartrequirement.TaskID(taskID),
		).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]TaskPartRequirementOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, TaskPartRequirementOut{
			ID:       row.ID,
			TaskID:   row.TaskID,
			EntityID: row.EntityID,
			Quantity: row.Quantity,
		})
	}
	return out, nil
}

// SetPartRequirements replaces a task's parts list wholesale.
//
// Replace rather than merge: the UI edits the list as a unit, and diffing on the
// client then reconciling here would be more code and more ways to be wrong.
func (r *TasksRepo) SetPartRequirements(ctx context.Context, groupID, taskID uuid.UUID, parts []TaskPartRequirementSet) error {
	tx, err := r.db.Tx(ctx)
	if err != nil {
		return err
	}

	if _, err := tx.TaskPartRequirement.Delete().
		Where(
			taskpartrequirement.GroupID(groupID),
			taskpartrequirement.TaskID(taskID),
		).
		Exec(ctx); err != nil {
		return rollback(tx, err)
	}

	for _, part := range parts {
		if err := tx.TaskPartRequirement.Create().
			SetGroupID(groupID).
			SetTaskID(taskID).
			SetEntityID(part.EntityID).
			SetQuantity(part.Quantity).
			Exec(ctx); err != nil {
			return rollback(tx, err)
		}
	}

	return tx.Commit()
}

// PartsUsed returns what a completion consumed.
func (r *TasksRepo) PartsUsed(ctx context.Context, groupID, completionID uuid.UUID) ([]TaskPartUsageOut, error) {
	rows, err := r.db.TaskPartUsage.Query().
		Where(
			taskpartusage.GroupID(groupID),
			taskpartusage.TaskCompletionID(completionID),
		).
		Order(ent.Asc(taskpartusage.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]TaskPartUsageOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, TaskPartUsageOut{
			ID:       row.ID,
			EntityID: row.EntityID,
			Quantity: row.Quantity,
		})
	}
	return out, nil
}
