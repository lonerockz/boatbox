package service

import (
	"context"

	"github.com/google/uuid"
)

// BlockedReasons explains why a task is not ready to start.
//
// Computed at read time, never stored: a stored flag would be wrong the moment
// the clock, a prerequisite, or the stock moved with nobody looking — the same
// reasoning as CrewQualificationOut.Expired.
//
// This is ADVISORY. Nothing in the write path consults it. A task may always be
// completed, because reality wins: the crew improvised, or the stock count was
// wrong, and the record has to be able to say so.
type BlockedReasons struct {
	// Prerequisites not yet done or cancelled.
	Dependencies []BlockingTask `json:"dependencies"`
	// Children still open.
	Subtasks []BlockingTask `json:"subtasks"`
	// Required parts with less on hand than the job needs.
	Parts []BlockingPart `json:"parts"`
}

// Any reports whether there is anything at all holding this task up.
func (b BlockedReasons) Any() bool {
	return len(b.Dependencies) > 0 || len(b.Subtasks) > 0 || len(b.Parts) > 0
}

type BlockingTask struct {
	ID     uuid.UUID `json:"id"`
	Title  string    `json:"title"`
	Status string    `json:"status"`
}

type BlockingPart struct {
	EntityID  uuid.UUID `json:"entityId"`
	Name      string    `json:"name"`
	Required  float64   `json:"required"`
	Available float64   `json:"available"`
}

// isFinished reports whether a status means "needs no further work".
func isFinished(status string) bool {
	return status == "done" || status == "cancelled"
}

// BlockedFor computes why a task is not ready.
//
// Each reason is independent and all are reported, so the UI can say which part
// is short rather than an unhelpful "blocked".
func (s *TaskService) BlockedFor(ctx context.Context, groupID, taskID uuid.UUID) (BlockedReasons, error) {
	var out BlockedReasons

	deps, err := s.tasks.Dependencies(ctx, groupID, taskID)
	if err != nil {
		return out, err
	}
	for _, d := range deps {
		if !isFinished(d.DependsOnStatus) {
			out.Dependencies = append(out.Dependencies, BlockingTask{
				ID:     d.DependsOnTaskID,
				Title:  d.DependsOnTitle,
				Status: d.DependsOnStatus,
			})
		}
	}

	children, err := s.tasks.Subtasks(ctx, groupID, taskID)
	if err != nil {
		return out, err
	}
	for _, c := range children {
		if !isFinished(c.Status) {
			out.Subtasks = append(out.Subtasks, BlockingTask{ID: c.ID, Title: c.Title, Status: c.Status})
		}
	}

	shortages, err := s.partShortages(ctx, groupID, taskID)
	if err != nil {
		return out, err
	}
	out.Parts = shortages

	return out, nil
}

// partShortages compares required parts against what upstream's inventory says
// is aboard.
func (s *TaskService) partShortages(ctx context.Context, groupID, taskID uuid.UUID) ([]BlockingPart, error) {
	required, err := s.tasks.PartRequirements(ctx, groupID, taskID)
	if err != nil {
		return nil, err
	}
	if len(required) == 0 {
		return nil, nil
	}

	var short []BlockingPart
	for _, req := range required {
		available, name, err := s.stock.QuantityOf(ctx, groupID, req.EntityID)
		if err != nil {
			// A part that has been deleted from inventory cannot be counted, but
			// it should not break the whole work list either. Treat it as absent
			// and let the UI show it as missing.
			short = append(short, BlockingPart{
				EntityID: req.EntityID, Name: req.EntityName, Required: req.Quantity, Available: 0,
			})
			continue
		}
		if available < req.Quantity {
			if name == "" {
				name = req.EntityName
			}
			short = append(short, BlockingPart{
				EntityID: req.EntityID, Name: name, Required: req.Quantity, Available: available,
			})
		}
	}
	return short, nil
}
