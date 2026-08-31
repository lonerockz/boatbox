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
)

// Controller carries the repositories the Boatbox handlers need.
//
// There is deliberately no crew repository here. Upstream already serves the
// roster at GET /v1/groups/members (repo.UserSummary: id, name, email), which
// is exactly what task assignment needs — so the frontend calls that rather
// than us maintaining a second view of who is aboard.
type Controller struct {
	Qualifications *boatrepo.QualificationsRepo
	Tasks          *boatrepo.TasksRepo
}

// NewController wires the crew/task repositories over the Boatbox ent client.
func NewController(boatDB *boatent.Client) *Controller {
	return &Controller{
		Qualifications: boatrepo.NewQualificationsRepo(boatDB),
		Tasks:          boatrepo.NewTasksRepo(boatDB),
	}
}
