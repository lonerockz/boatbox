package boat

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/boat/service"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// TaskDependencyCreate is the payload for adding a prerequisite.
type TaskDependencyCreate struct {
	DependsOnTaskID uuid.UUID `json:"dependsOnTaskId" validate:"required"`
}

// HandleTaskDependencies godoc
//
//	@Summary		Get Task Prerequisites
//	@Description	Tasks that must happen before this one.
//	@Tags			Boat
//	@Produce		json
//	@Param			id	path		string	true	"Task ID"
//	@Success		200	{array}		repo.TaskDependencyOut
//	@Router			/v1/boat/tasks/{id}/dependencies [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskDependencies() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) ([]repo.TaskDependencyOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Tasks.Dependencies(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleTaskDependencyAdd godoc
//
//	@Summary		Add Task Prerequisite
//	@Description	Records ordering. Rejected with 422 if it would create a cycle.
//	@Tags			Boat
//	@Produce		json
//	@Param			id		path		string					true	"Task ID"
//	@Param			payload	body		TaskDependencyCreate	true	"Prerequisite"
//	@Success		201		{object}	repo.TaskDependencyOut
//	@Router			/v1/boat/tasks/{id}/dependencies [POST]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskDependencyAdd() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, data TaskDependencyCreate) (repo.TaskDependencyOut, error) {
		auth := services.NewContext(r.Context())
		out, err := ctrl.TaskSvc.AddDependency(auth, auth.GID, ID, data.DependsOnTaskID)
		return out, mapDomainError(err)
	}

	return adapters.ActionID("id", fn, http.StatusCreated)
}

// HandleTaskDependencyRemove godoc
//
//	@Summary	Remove Task Prerequisite
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path	string	true	"Dependency ID"
//	@Success	204
//	@Router		/v1/boat/dependencies/{id} [DELETE]
//	@Security	Bearer
func (ctrl *Controller) HandleTaskDependencyRemove() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		_, err := ctrl.Tasks.RemoveDependency(auth, auth.GID, ID)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}

// HandleTaskSubtasks godoc
//
//	@Summary	Get Sub-tasks
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path		string	true	"Task ID"
//	@Success	200	{array}		repo.TaskOut
//	@Router		/v1/boat/tasks/{id}/subtasks [GET]
//	@Security	Bearer
func (ctrl *Controller) HandleTaskSubtasks() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) ([]repo.TaskOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Tasks.Subtasks(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleTaskBlocked godoc
//
//	@Summary		Why a Task Is Blocked
//	@Description	Unmet prerequisites, open sub-tasks, and short parts. Advisory only — a blocked task can still be completed.
//	@Tags			Boat
//	@Produce		json
//	@Param			id	path		string	true	"Task ID"
//	@Success		200	{object}	service.BlockedReasons
//	@Router			/v1/boat/tasks/{id}/blocked [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskBlocked() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (service.BlockedReasons, error) {
		auth := services.NewContext(r.Context())
		return ctrl.TaskSvc.BlockedFor(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}
