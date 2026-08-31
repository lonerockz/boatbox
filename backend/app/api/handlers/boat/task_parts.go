package boat

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// TaskPartsSet replaces a task's whole parts list.
type TaskPartsSet struct {
	Parts []repo.TaskPartRequirementSet `json:"parts"`
}

// HandleTaskParts godoc
//
//	@Summary		Get Required Parts
//	@Description	Parts the job is expected to need, with the name and quantity aboard.
//	@Tags			Boat
//	@Produce		json
//	@Param			id	path		string	true	"Task ID"
//	@Success		200	{array}		repo.TaskPartRequirementOut
//	@Router			/v1/boat/tasks/{id}/parts [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskParts() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) ([]repo.TaskPartRequirementOut, error) {
		auth := services.NewContext(r.Context())

		parts, err := ctrl.Tasks.PartRequirements(auth, auth.GID, ID)
		if err != nil {
			return nil, err
		}

		// Resolve names from the inventory domain. No join exists across the two
		// ent packages, so this is a lookup per part — fine for the handful a job
		// needs, and it keeps the parts table free of stale copies of names.
		for i := range parts {
			if _, name, err := ctrl.Stock.QuantityOf(auth, auth.GID, parts[i].EntityID); err == nil {
				parts[i].EntityName = name
			}
		}
		return parts, nil
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleTaskPartsSet godoc
//
//	@Summary		Set Required Parts
//	@Description	Replaces the task's parts list wholesale.
//	@Tags			Boat
//	@Produce		json
//	@Param			id		path	string			true	"Task ID"
//	@Param			payload	body	TaskPartsSet	true	"Parts"
//	@Success		204
//	@Router			/v1/boat/tasks/{id}/parts [PUT]
//	@Security		Bearer
func (ctrl *Controller) HandleTaskPartsSet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID, data TaskPartsSet) (any, error) {
		auth := services.NewContext(r.Context())
		return nil, ctrl.Tasks.SetPartRequirements(auth, auth.GID, ID, data.Parts)
	}

	return adapters.ActionID("id", fn, http.StatusNoContent)
}

// HandleCompletionParts godoc
//
//	@Summary		Get Parts Used
//	@Description	What one completion actually consumed.
//	@Tags			Boat
//	@Produce		json
//	@Param			id	path		string	true	"Completion ID"
//	@Success		200	{array}		repo.TaskPartUsageOut
//	@Router			/v1/boat/completions/{id}/parts [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleCompletionParts() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) ([]repo.TaskPartUsageOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Tasks.PartsUsed(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}
