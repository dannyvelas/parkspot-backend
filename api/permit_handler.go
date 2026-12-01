package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/errs"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/go-chi/chi/v5"
)

type permitHandler struct {
	permitService app.PermitService
}

func newPermitHandler(permitService app.PermitService) permitHandler {
	return permitHandler{
		permitService: permitService,
	}
}

func (h permitHandler) get(status models.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := util.ToPosInt(r.URL.Query().Get("limit"))
		page := util.ToPosInt(r.URL.Query().Get("page"))
		reversed := util.ToBool(r.URL.Query().Get("reversed"))
		search := r.URL.Query().Get("search")

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("error getting access payload: %w", err))
			return
		}

		residentID := ""
		if accessPayload.Role == models.ResidentRole {
			residentID = accessPayload.ID
		}

		permitsWithMetadata, err := h.permitService.GetAll(status, limit, page, reversed, search, residentID)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, permitsWithMetadata)
	}
}

func (h permitHandler) getOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := util.ToPosInt(chi.URLParam(r, "id"))
		if id == 0 {
			respondError(w, r, MissingIDField)
			return
		}

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.getOne: error getting access payload: %w", err))
			return
		}

		permit, err := h.permitService.GetOne(id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		if accessPayload.Role == models.ResidentRole && permit.ResidentID != accessPayload.ID {
			respondError(w, r, errs.NewUnauthorized("resident cannot view permit of another resident"))
			return
		}

		respondJSON(w, r, http.StatusOK, permit)
	}
}

func (h permitHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var newPermitReq models.Permit
		if err := json.NewDecoder(r.Body).Decode(&newPermitReq); err != nil {
			respondError(w, r, Malformed("NewPermitReq"))
			return
		}

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_router.createPermit: error getting access payload: %w", err))
			return
		}

		if accessPayload.Role == models.ResidentRole {
			if newPermitReq.ExceptionReason != "" {
				message := "Residents cannot request parking permits with exceptions"
				respondError(w, r, BadRequest(message))
				return
			}
			if newPermitReq.ResidentID != "" && newPermitReq.ResidentID != accessPayload.ID {
				respondError(w, r, BadRequest("Residents cannot request a parking permit for another resident"))
				return
			}
			if newPermitReq.ResidentID == "" {
				newPermitReq.ResidentID = accessPayload.ID
			}
		}

		if !models.IsResidentID(newPermitReq.ResidentID) {
			respondError(w, r, InvalidResID)
			return
		}
		if newPermitReq.CarID != "" && !util.IsUUIDV4(newPermitReq.CarID) {
			respondError(w, r, IDNotUUID)
			return
		}
		if newPermitReq.CarID == "" && newPermitReq.LicensePlate == "" {
			respondError(w, r, errs.EmptyFields("licensePlate"))
			return
		}

		createdPermit, err := h.permitService.Create(newPermitReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, createdPermit)
	}
}

func (h permitHandler) deleteOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := util.ToPosInt(chi.URLParam(r, "id"))
		if id == 0 {
			respondError(w, r, MissingIDField)
			return
		}

		err := h.permitService.Delete(id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted permit"})
	}
}

func (h permitHandler) edit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var editPermitReq models.Permit
		if err := json.NewDecoder(r.Body).Decode(&editPermitReq); err != nil {
			respondError(w, r, Malformed("EditPermitReq"))
			return
		}
		if editPermitReq.ID == 0 {
			respondError(w, r, MissingIDField)
			return
		}

		permit, err := h.permitService.Update(editPermitReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, permit)
	}
}
