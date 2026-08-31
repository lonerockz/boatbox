// Package service holds Boatbox domain logic that spans more than one
// repository — currently qualification gating on task assignment.
package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
)

// ErrNotQualified is returned when a task would be assigned to a crew member
// who does not currently hold the qualification it requires.
var ErrNotQualified = errors.New("crew member is not qualified for this task")

// StockReader is the slice of inventory the task domain needs.
//
// An interface rather than the concrete repo so the service can be tested
// without standing up upstream's entire ent client — the blocked-state logic is
// worth testing on its own.
type StockReader interface {
	// QuantityOf returns how many are aboard, and the part's name.
	QuantityOf(ctx context.Context, groupID, entityID uuid.UUID) (float64, string, error)
	// Consume decrements stock. May take the count negative; see repo.StockRepo.
	Consume(ctx context.Context, groupID, entityID uuid.UUID, used float64) error
}

// TaskService applies the rules that sit above plain task CRUD.
type TaskService struct {
	tasks *repo.TasksRepo
	crew  *repo.CrewQualificationsRepo
	stock StockReader
}

func NewTaskService(tasks *repo.TasksRepo, crew *repo.CrewQualificationsRepo, stock StockReader) *TaskService {
	return &TaskService{tasks: tasks, crew: crew, stock: stock}
}

// checkQualified enforces the gate.
//
// This BLOCKS rather than warns. On a boat the failure mode of a warning is
// someone servicing the engine who is not signed off on it, which is the exact
// situation recording qualifications is meant to prevent. If supervised
// training turns out to need an override, add an explicit flag to the request
// rather than softening this to a warning — an override you have to ask for is
// auditable; a warning nobody reads is not.
//
// A lapsed qualification counts as not qualified; see repo.IsQualified.
func (s *TaskService) checkQualified(ctx context.Context, groupID uuid.UUID, assignee, required *uuid.UUID) error {
	if assignee == nil || required == nil {
		return nil // unassigned, or no qualification required
	}

	ok, err := s.crew.IsQualified(ctx, groupID, *assignee, *required)
	if err != nil {
		return err
	}
	if !ok {
		// Deliberately a plain wrapped sentinel, not an HTTP error: the domain
		// layer has no business knowing about status codes. The handler maps
		// this to 422 — see boat.mapDomainError.
		return fmt.Errorf("%w: they do not hold a current sign-off for it", ErrNotQualified)
	}
	return nil
}

// Create adds a task, refusing an assignment the crew member is not qualified for.
//
// A new task has no children yet, so its parent cannot form a cycle — only the
// self-reference case is possible, and that needs an ID we do not have until
// after the insert. Update carries the full check.
func (s *TaskService) Create(ctx context.Context, groupID uuid.UUID, data repo.TaskCreate) (repo.TaskOut, error) {
	if err := s.checkQualified(ctx, groupID, data.AssignedUserID, data.RequiredQualificationID); err != nil {
		return repo.TaskOut{}, err
	}
	return s.tasks.Create(ctx, groupID, data)
}

// Update edits a task, applying the qualification gate and the parent-cycle
// guard.
func (s *TaskService) Update(ctx context.Context, groupID, id uuid.UUID, data repo.TaskUpdate) (repo.TaskOut, error) {
	if err := s.checkQualified(ctx, groupID, data.AssignedUserID, data.RequiredQualificationID); err != nil {
		return repo.TaskOut{}, err
	}
	if data.ParentTaskID != nil {
		if err := s.checkParentCycle(ctx, groupID, id, *data.ParentTaskID); err != nil {
			return repo.TaskOut{}, err
		}
	}
	return s.tasks.Update(ctx, groupID, id, data)
}

// AddDependency records that a task waits for another, rejecting cycles.
func (s *TaskService) AddDependency(ctx context.Context, groupID, taskID, dependsOnID uuid.UUID) (repo.TaskDependencyOut, error) {
	if err := s.checkDependencyCycle(ctx, groupID, taskID, dependsOnID); err != nil {
		return repo.TaskDependencyOut{}, err
	}
	return s.tasks.AddDependency(ctx, groupID, taskID, dependsOnID)
}
