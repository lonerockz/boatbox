// Package boat holds HTTP handlers for the Boatbox crew/task domain.
//
// These live under app/api/handlers/ rather than internal/boat/ for one
// practical reason: `task swag` scans backend/app/api/ recursively, so handlers
// placed here get OpenAPI definitions and generated TypeScript types with no
// change to the Taskfile. Domain logic still belongs in internal/boat/.
package boat

import (
	boatent "github.com/sysadminsmedia/homebox/backend/internal/boat/ent"
	boatrepo "github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	boatservice "github.com/sysadminsmedia/homebox/backend/internal/boat/service"
	hbrepo "github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

// Controller carries the repositories the Boatbox handlers need.
//
// There is deliberately no crew repository here. Upstream already serves the
// roster at GET /v1/groups/members (repo.UserSummary: id, name, email), which
// is exactly what task assignment needs — so the frontend calls that rather
// than us maintaining a second view of who is aboard.
type Controller struct {
	Qualifications     *boatrepo.QualificationsRepo
	CrewQualifications *boatrepo.CrewQualificationsRepo
	Tasks              *boatrepo.TasksRepo
	Stock              *boatrepo.StockRepo

	// TaskSvc applies qualification gating on assignment. Handlers that create
	// or update a task must go through it, not straight to the repo.
	TaskSvc *boatservice.TaskService
}

// NewController wires the crew/task repositories over the Boatbox ent client.
//
// It also takes upstream's entity repository, which is the single point where
// this domain reads and adjusts inventory: checking whether the parts for a job
// are aboard, and decrementing stock when they are used.
func NewController(boatDB *boatent.Client, entities *hbrepo.EntityRepository) *Controller {
	tasks := boatrepo.NewTasksRepo(boatDB)
	crewQuals := boatrepo.NewCrewQualificationsRepo(boatDB)
	stock := boatrepo.NewStockRepo(entities)

	return &Controller{
		Qualifications:     boatrepo.NewQualificationsRepo(boatDB),
		CrewQualifications: crewQuals,
		Tasks:              tasks,
		Stock:              stock,
		TaskSvc:            boatservice.NewTaskService(tasks, crewQuals, stock),
	}
}
