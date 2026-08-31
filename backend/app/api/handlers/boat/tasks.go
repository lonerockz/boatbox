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

// HandleTasksGetAll godoc
//
//	@Summary		Get All Tasks
//	@Description	Work aboard, soonest due first. Pass open=true for the work list.
//	@Tags			Boat
//	@Produce		json
//	@Param			open		query		bool	false	"Only tasks not yet finished"
//	@Param			status		query		string	false	"Filter by status"
//	@Param			assignedTo	query		string	false	"Filter by assigned user ID"
//	@Param			entityId	query		string	false	"Filter by the item or location the task concerns"
//	@Success		200			{array}		repo.TaskOut
//	@Router			/v1/boat/tasks [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleTasksGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request) ([]repo.TaskOut, error) {
		auth := services.NewContext(r.Context())

		q := repo.TaskQuery{
			OpenOnly: r.URL.Query().Get("open") == "true",
		}
		if statuses, ok := r.URL.Query()["status"]; ok {
			q.Status = statuses
		}
		// Malformed UUIDs are ignored rather than rejected: a bad filter should
		// return an unfiltered list, not a 400 that hides the work list.
		if raw := r.URL.Query().Get("assignedTo"); raw != "" {
			if id, err := uuid.Parse(raw); err == nil {
				q.AssignedUserID = &id
			}
		}
		if raw := r.URL.Query().Get("entityId"); raw != "" {
			if id, err := uuid.Parse(raw); err == nil {
				q.EntityID = &id
			}
		}

		return ctrl.Tasks.GetAll(auth, auth.GID, q)
	}

	return adapters.Command(fn, http.StatusOK)
}

// HandleTaskGet godoc
//
//	@Summary	Get Task
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path		string	true	"Task ID"
//	@Success	200	{object}	repo.TaskOut
//	@Router		/v1/boat/tasks/{id} [GET]
//	@Security	Bearer
func (ctrl *Controller) HandleTaskGet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.TaskOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Tasks.Get(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleTasksCreate godoc
//
//	@Summary	Create Task
//	@Tags		Boat
//	@Produce	json
//	@Param		payload	body		repo.TaskCreate	true	"Task Data"
//	@Success	201		{object}	repo.TaskOut
//	@Router		/v1/boat/tasks [POST]
//	@Security	Bearer
func (ctrl *Controller) HandleTasksCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, data repo.TaskCreate) (repo.TaskOut, error) {
		auth := services.NewContext(r.Context())
		out, err := ctrl.TaskSvc.Create(auth, auth.GID, data)
		return out, mapDomainError(err)
	}

	return adapters.Action(fn, http.StatusCreated)
}

// HandleTaskUpdate godoc
//
//	@Summary	Update Task
//	@Tags		Boat
//	@Produce	json
//	@Param		id		path		string			true	"Task ID"
//	@Param		payload	body		repo.TaskUpdate	true	"Task Data"
//	@Success	200		{object}	repo.TaskOut
//	@Router		/v1/boat/tasks/{id} [PUT]
//	@Security	Bearer
func (ctrl *Controller) HandleTaskUpdate() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, data repo.TaskUpdate) (repo.TaskOut, error) {
		auth := services.NewContext(r.Context())
		out, err := ctrl.TaskSvc.Update(auth, auth.GID, ID, data)
		return out, mapDomainError(err)
	}

	return adapters.ActionID("id", fn, http.StatusOK)
}

// HandleTaskDelete godoc
//
//	@Summary	Delete Task
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path	string	true	"Task ID"
//	@Success	204
//	@Router		/v1/boat/tasks/{id} [DELETE]
//	@Security	Bearer
func (ctrl *Controller) HandleTaskDelete() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		_, err := ctrl.Tasks.Delete(auth, auth.GID, ID)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}

// HandleTaskComplete godoc
//
//	@Summary		Complete Task
//	@Description	Marks the task done and records who did it, in one transaction.
//	@Tags			Boat
//	@Produce		json
//	@Param			id		path		string				true	"Task ID"
//	@Param			payload	body		repo.TaskComplete	true	"Completion Data"
//	@Success		201		{object}	service.CompletionResult
//	@Router			/v1/boat/tasks/{id}/complete [POST]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskComplete() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, data repo.TaskComplete) (service.CompletionResult, error) {
		auth := services.NewContext(r.Context())
		// The acting user is the one who did the work.
		uid := auth.UID
		out, err := ctrl.TaskSvc.Complete(auth, auth.GID, ID, &uid, data)
		return out, mapDomainError(err)
	}

	return adapters.ActionID("id", fn, http.StatusCreated)
}

// HandleTaskCompletions godoc
//
//	@Summary		Get Task History
//	@Description	Who completed this task and when — the ship's record.
//	@Tags			Boat
//	@Produce		json
//	@Param			id	path		string	true	"Task ID"
//	@Success		200	{array}		repo.TaskCompletionOut
//	@Router			/v1/boat/tasks/{id}/completions [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskCompletions() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) ([]repo.TaskCompletionOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Tasks.Completions(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}
