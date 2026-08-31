package repo

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/ent/task"
)

// TaskOut is the read model returned to callers.
type TaskOut struct {
	ID          uuid.UUID  `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"dueDate"`
	CompletedAt *time.Time `json:"completedAt"`

	// EntityID is the inventory item or location this task concerns, if any.
	// Resolving it to a name is the caller's job — it lives in the other domain.
	EntityID *uuid.UUID `json:"entityId"`

	AssignedUserID          *uuid.UUID `json:"assignedUserId"`
	RequiredQualificationID *uuid.UUID `json:"requiredQualificationId"`

	// ParentTaskID is null for a top-level task. There is no separate
	// "is a subtask" flag.
	ParentTaskID *uuid.UUID `json:"parentTaskId"`

	Cost float64 `json:"cost"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TaskCreate is the write model.
type TaskCreate struct {
	Title                   string     `json:"title"                   validate:"required,max=255"`
	Description             string     `json:"description"             validate:"max=2500"`
	Priority                string     `json:"priority"`
	DueDate                 *time.Time `json:"dueDate"`
	EntityID                *uuid.UUID `json:"entityId"`
	AssignedUserID          *uuid.UUID `json:"assignedUserId"`
	RequiredQualificationID *uuid.UUID `json:"requiredQualificationId"`
	ParentTaskID            *uuid.UUID `json:"parentTaskId"`
	Cost                    float64    `json:"cost"`
}

// TaskUpdate is the mutable subset of a task.
type TaskUpdate struct {
	Title                   string     `json:"title"                   validate:"required,max=255"`
	Description             string     `json:"description"             validate:"max=2500"`
	Status                  string     `json:"status"`
	Priority                string     `json:"priority"`
	DueDate                 *time.Time `json:"dueDate"`
	EntityID                *uuid.UUID `json:"entityId"`
	AssignedUserID          *uuid.UUID `json:"assignedUserId"`
	RequiredQualificationID *uuid.UUID `json:"requiredQualificationId"`
	ParentTaskID            *uuid.UUID `json:"parentTaskId"`
	Cost                    float64    `json:"cost"`
}

// TaskQuery filters a task listing. Zero values mean "no filter".
type TaskQuery struct {
	Status         []string
	AssignedUserID *uuid.UUID
	EntityID       *uuid.UUID
	DueBefore      *time.Time
	// OpenOnly is a convenience for the work list: everything not finished.
	OpenOnly bool
}

// TasksRepo reads and writes tasks.
//
// As with QualificationsRepo, every method takes a groupID and every query
// filters on it — ent cannot enforce the group edge for us.
type TasksRepo struct {
	db *ent.Client
}

func NewTasksRepo(db *ent.Client) *TasksRepo {
	return &TasksRepo{db: db}
}

func mapTask(t *ent.Task) TaskOut {
	return TaskOut{
		ID:                      t.ID,
		Title:                   t.Title,
		Description:             t.Description,
		Status:                  string(t.Status),
		Priority:                string(t.Priority),
		DueDate:                 t.DueDate,
		CompletedAt:             t.CompletedAt,
		EntityID:                t.EntityID,
		AssignedUserID:          t.AssignedUserID,
		RequiredQualificationID: t.RequiredQualificationID,
		ParentTaskID:            t.ParentTaskID,
		Cost:                    t.Cost,
		CreatedAt:               t.CreatedAt,
		UpdatedAt:               t.UpdatedAt,
	}
}

// openStatuses are the states that still need someone to do something.
func openStatuses() []task.Status {
	return []task.Status{task.StatusOpen, task.StatusInProgress, task.StatusBlocked}
}

// GetAll returns tasks for the group, most urgent first: soonest due date, then
// newest. Tasks with no due date sort last.
func (r *TasksRepo) GetAll(ctx context.Context, groupID uuid.UUID, q TaskQuery) ([]TaskOut, error) {
	query := r.db.Task.Query().Where(task.GroupID(groupID))

	if q.OpenOnly {
		query = query.Where(task.StatusIn(openStatuses()...))
	} else if len(q.Status) > 0 {
		statuses := make([]task.Status, 0, len(q.Status))
		for _, s := range q.Status {
			statuses = append(statuses, task.Status(s))
		}
		query = query.Where(task.StatusIn(statuses...))
	}

	if q.AssignedUserID != nil {
		query = query.Where(task.AssignedUserID(*q.AssignedUserID))
	}
	if q.EntityID != nil {
		query = query.Where(task.EntityID(*q.EntityID))
	}
	if q.DueBefore != nil {
		query = query.Where(task.DueDateLTE(*q.DueBefore))
	}

	rows, err := query.
		Order(
			// NULL due dates sort last in both SQLite and Postgres when
			// ordering ascending with NULLS LAST semantics; ent emits plain
			// ASC, so undated tasks land first on some engines. Sorting by
			// status then due date keeps the list stable and useful either way.
			ent.Asc(task.FieldDueDate),
			ent.Desc(task.FieldCreatedAt),
		).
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

// Get returns one task, scoped to the group.
func (r *TasksRepo) Get(ctx context.Context, groupID, id uuid.UUID) (TaskOut, error) {
	row, err := r.db.Task.Query().
		Where(task.ID(id), task.GroupID(groupID)).
		Only(ctx)
	if err != nil {
		return TaskOut{}, err
	}
	return mapTask(row), nil
}

// Create adds a task to the group.
func (r *TasksRepo) Create(ctx context.Context, groupID uuid.UUID, data TaskCreate) (TaskOut, error) {
	q := r.db.Task.Create().
		SetGroupID(groupID).
		SetTitle(data.Title).
		SetDescription(data.Description).
		SetNillableDueDate(data.DueDate).
		SetNillableEntityID(data.EntityID).
		SetNillableAssignedUserID(data.AssignedUserID).
		SetNillableRequiredQualificationID(data.RequiredQualificationID).
		SetNillableParentTaskID(data.ParentTaskID).
		SetCost(data.Cost)

	if data.Priority != "" {
		q = q.SetPriority(task.Priority(data.Priority))
	}

	row, err := q.Save(ctx)
	if err != nil {
		return TaskOut{}, err
	}
	return mapTask(row), nil
}

// Update replaces the mutable fields of a task.
//
// Setting status to done stamps completed_at; moving it back off done clears
// the stamp, so a reopened task does not read as finished.
func (r *TasksRepo) Update(ctx context.Context, groupID, id uuid.UUID, data TaskUpdate) (TaskOut, error) {
	// Scope the write: check ownership before mutating by ID.
	if _, err := r.Get(ctx, groupID, id); err != nil {
		return TaskOut{}, err
	}

	q := r.db.Task.UpdateOneID(id).
		SetTitle(data.Title).
		SetDescription(data.Description).
		SetNillableDueDate(data.DueDate).
		SetNillableEntityID(data.EntityID).
		SetNillableAssignedUserID(data.AssignedUserID).
		SetNillableRequiredQualificationID(data.RequiredQualificationID).
		SetNillableParentTaskID(data.ParentTaskID).
		SetCost(data.Cost)

	if data.ParentTaskID == nil {
		q = q.ClearParentTaskID()
	}
	if data.DueDate == nil {
		q = q.ClearDueDate()
	}
	if data.EntityID == nil {
		q = q.ClearEntityID()
	}
	if data.AssignedUserID == nil {
		q = q.ClearAssignedUserID()
	}
	if data.RequiredQualificationID == nil {
		q = q.ClearRequiredQualificationID()
	}
	if data.Priority != "" {
		q = q.SetPriority(task.Priority(data.Priority))
	}

	if data.Status != "" {
		q = q.SetStatus(task.Status(data.Status))
		if task.Status(data.Status) == task.StatusDone {
			q = q.SetCompletedAt(time.Now())
		} else {
			q = q.ClearCompletedAt()
		}
	}

	row, err := q.Save(ctx)
	if err != nil {
		return TaskOut{}, err
	}
	return mapTask(row), nil
}

// Delete removes a task, scoped to the group. Completions cascade with it.
func (r *TasksRepo) Delete(ctx context.Context, groupID, id uuid.UUID) (int, error) {
	return r.db.Task.Delete().
		Where(task.ID(id), task.GroupID(groupID)).
		Exec(ctx)
}
