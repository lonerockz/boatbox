package boat

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"

	"github.com/sysadminsmedia/homebox/backend/internal/boat/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleQualificationsGetAll godoc
//
//	@Summary		Get All Qualifications
//	@Description	Capabilities crew can be signed off on, e.g. "Diesel Engine".
//	@Tags			Boat
//	@Produce		json
//	@Success		200	{array}		repo.QualificationOut
//	@Router			/v1/boat/qualifications [GET]
//	@Security		Bearer
func (ctrl *Controller) HandleQualificationsGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request) ([]repo.QualificationOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Qualifications.GetAll(auth, auth.GID)
	}

	return adapters.Command(fn, http.StatusOK)
}

// HandleQualificationGet godoc
//
//	@Summary	Get Qualification
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path		string	true	"Qualification ID"
//	@Success	200	{object}	repo.QualificationOut
//	@Router		/v1/boat/qualifications/{id} [GET]
//	@Security	Bearer
func (ctrl *Controller) HandleQualificationGet() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (repo.QualificationOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Qualifications.Get(auth, auth.GID, ID)
	}

	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleQualificationsCreate godoc
//
//	@Summary	Create Qualification
//	@Tags		Boat
//	@Produce	json
//	@Param		payload	body		repo.QualificationCreate	true	"Qualification Data"
//	@Success	201		{object}	repo.QualificationOut
//	@Router		/v1/boat/qualifications [POST]
//	@Security	Bearer
func (ctrl *Controller) HandleQualificationsCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, data repo.QualificationCreate) (repo.QualificationOut, error) {
		auth := services.NewContext(r.Context())
		return ctrl.Qualifications.Create(auth, auth.GID, data)
	}

	return adapters.Action(fn, http.StatusCreated)
}

// HandleQualificationDelete godoc
//
//	@Summary	Delete Qualification
//	@Tags		Boat
//	@Produce	json
//	@Param		id	path	string	true	"Qualification ID"
//	@Success	204
//	@Router		/v1/boat/qualifications/{id} [DELETE]
//	@Security	Bearer
func (ctrl *Controller) HandleQualificationDelete() errchain.HandlerFunc {
	fn := func(r *http.Request, ID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		_, err := ctrl.Qualifications.Delete(auth, auth.GID, ID)
		return nil, err
	}

	return adapters.CommandID("id", fn, http.StatusNoContent)
}
