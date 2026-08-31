package boat

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleCrewQualificationsGetAll godoc
//
//	@Summary		Get All Crew Sign-offs
//	@Description	Who is signed off on what, with expiry. Pass userId to filter.
//	@Tags			Boat
//	@Produce		json
//	@Param			userId	query		string	false	"Filter to one crew member"
//	@Success		200		{array}		repo.CrewQualificationOut
//	@Router			/v1/boat/crew-qualifications [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleCrewQualificationsGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request) ([]repo.CrewQualificationOut, error) {
		auth := services.NewContext(r.Context())

		if raw := r.URL.Query().Get("userId"); raw != "" {
			if id, err := uuid.Parse(raw); err == nil {
				return ctrl.CrewQualifications.GetForUser(auth, auth.GID, id)
			}
		}
		return ctrl.CrewQualifications.GetAll(auth, auth.GID)
	}

	return adapters.Command(fn, http.StatusOK)
}

// HandleCrewQualificationGrant godoc
//
//	@Summary		Sign Off a Crew Member
//	@Description	Grants a qualification, or renews it if already held.
//	@Tags			Boat
//	@Produce		json
//	@Param			payload	body		repo.CrewQualificationGrant	true	"Sign-off Data"
//	@Success		201		{object}	repo.CrewQualificationOut
//	@Router			/v1/boat/crew-qualifications [POST]
//	@Security		Bearer
func (ctrl *Controller) HandleCrewQualificationGrant() errchain.HandlerFunc {
	fn := func(r *http.Request, data repo.CrewQualificationGrant) (repo.CrewQualificationOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.CrewQualifications.Grant(auth, auth.GID, data)
	}

	return adapters.Action(fn, http.StatusCreated)
}

// HandleCrewQualificationRevoke godoc
//
//	@Summary	Revoke a Crew Sign-off
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path	string	true	"Crew Qualification ID"
//	@Success	204
//	@Router		/v1/boat/crew-qualifications/{id} [DELETE]
//	@Security	Bearer
func (ctrl *Controller) HandleCrewQualificationRevoke() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		_, err := ctrl.CrewQualifications.Revoke(auth, auth.GID, ID)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}
