package repo

import (
	"context"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/task"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/taskdependency"
)

// TaskDependencyOut is one ordering edge: this task waits for that one.
type TaskDependencyOut struct {
	ID              uuid.UUID `json:"id"`
	TaskID          uuid.UUID `json:"taskId"`
	DependsOnTaskID uuid.UUID `json:"dependsOnTaskId"`

	// Denormalised for display so the UI need not re-fetch every prerequisite.
	DependsOnTitle  string `json:"dependsOnTitle"`
	DependsOnStatus string `json:"dependsOnStatus"`
}

// Dependencies returns the prerequisites of one task.
func (r *TasksRepo) Dependencies(ctx context.Context, groupID, taskID uuid.UUID) ([]TaskDependencyOut, error) {
	rows, err := r.db.TaskDependency.Query().
		Where(
			taskdependency.GroupID(groupID),
			taskdependency.TaskID(taskID),
		).
		WithDependsOn().
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]TaskDependencyOut, 0, len(rows))
	for _, row := range rows {
		d := TaskDependencyOut{
			ID:              row.ID,
			TaskID:          row.TaskID,
			DependsOnTaskID: row.DependsOnTaskID,
		}
		if row.Edges.DependsOn != nil {
			d.DependsOnTitle = row.Edges.DependsOn.Title
			d.DependsOnStatus = string(row.Edges.DependsOn.Status)
		}
		out = append(out, d)
	}
	return out, nil
}

// AddDependency records that taskID must wait for dependsOnID.
//
// Callers must go through service.TaskService, which rejects cycles first. This
// method does no graph validation of its own.
func (r *TasksRepo) AddDependency(ctx context.Context, groupID, taskID, dependsOnID uuid.UUID) (TaskDependencyOut, error) {
	row, err := r.db.TaskDependency.Create().
		SetGroupID(groupID).
		SetTaskID(taskID).
		SetDependsOnTaskID(dependsOnID).
		Save(ctx)
	if err != nil {
		return TaskDependencyOut{}, err
	}
	return TaskDependencyOut{
		ID:              row.ID,
		TaskID:          row.TaskID,
		DependsOnTaskID: row.DependsOnTaskID,
	}, nil
}

// RemoveDependency drops one ordering edge, scoped to the group.
func (r *TasksRepo) RemoveDependency(ctx context.Context, groupID, id uuid.UUID) (int, error) {
	return r.db.TaskDependency.Delete().
		Where(
			taskdependency.ID(id),
			taskdependency.GroupID(groupID),
		).
		Exec(ctx)
}

// DependencyEdges returns every dependency edge in the group as
// task -> [prerequisites].
//
// The whole group is loaded in one query because the cycle check needs to walk
// arbitrarily far, and a boat has tens of tasks. Repeated single-row lookups
// would be both slower and harder to reason about.
func (r *TasksRepo) DependencyEdges(ctx context.Context, groupID uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	rows, err := r.db.TaskDependency.Query().
		Where(taskdependency.GroupID(groupID)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	edges := make(map[uuid.UUID][]uuid.UUID, len(rows))
	for _, row := range rows {
		edges[row.TaskID] = append(edges[row.TaskID], row.DependsOnTaskID)
	}
	return edges, nil
}

// ParentEdges returns child -> parent for every task in the group that has one.
func (r *TasksRepo) ParentEdges(ctx context.Context, groupID uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	rows, err := r.db.Task.Query().
		Where(
			task.GroupID(groupID),
			task.ParentTaskIDNotNil(),
		).
		Select(task.FieldID, task.FieldParentTaskID).
		All(ctx)
	if err != nil {
		return nil, err
	}

	parents := make(map[uuid.UUID]uuid.UUID, len(rows))
	for _, row := range rows {
		if row.ParentTaskID != nil {
			parents[row.ID] = *row.ParentTaskID
		}
	}
	return parents, nil
}

// Subtasks returns the direct children of a task.
func (r *TasksRepo) Subtasks(ctx context.Context, groupID, parentID uuid.UUID) ([]TaskOut, error) {
	rows, err := r.db.Task.Query().
		Where(
			task.GroupID(groupID),
			task.ParentTaskID(parentID),
		).
		Order(ent.Asc(task.FieldCreatedAt)).
		All(ctx)
	if err != nil {
		return nil, err
	}

	out := make([]TaskOut, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapTask(row))
	}
	return out, nil
}
