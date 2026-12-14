package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/dannyvelas/parkspot-backend/app"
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

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.get: error getting access payload: %w", err))
			return
		}

		filter := models.PermitFilter{Status: status, Search: search}
		pagination := app.Pagination{Limit: limit, Page: page, Reversed: reversed}
		permitsWithMetadata, err := h.permitService.GetAll(actor, filter, pagination)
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

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.getOne: error getting access payload: %w", err))
			return
		}

		permit, err := h.permitService.GetOne(actor, id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, permit)
	}
}

func (h permitHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var newPermitReq struct {
			ResidentID      string    `json:"residentID"`
			CarID           string    `json:"carID"`
			LicensePlate    string    `json:"licensePlate"`
			Color           string    `json:"color"`
			Make            string    `json:"make"`
			Model           string    `json:"model"`
			StartDate       time.Time `json:"startDate"`
			EndDate         time.Time `json:"endDate"`
			ExceptionReason string    `json:"exceptionReason,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&newPermitReq); err != nil {
			respondError(w, r, Malformed("NewPermitReq"))
			return
		}
		if newPermitReq.CarID != "" && !util.IsUUIDV4(newPermitReq.CarID) {
			respondError(w, r, IDNotUUID)
			return
		}
		if newPermitReq.CarID == "" && newPermitReq.LicensePlate == "" {
			respondError(w, r, app.InvalidFields{Message: "One or more missing fields: licensePlate"})
			return
		}
		if newPermitReq.ResidentID != "" && !models.IsResidentID(newPermitReq.ResidentID) {
			respondError(w, r, InvalidResID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.create: error getting access payload: %w", err))
			return
		}

		desiredPermit := models.Permit{
			ResidentID:      newPermitReq.ResidentID,
			CarID:           newPermitReq.CarID,
			LicensePlate:    newPermitReq.LicensePlate,
			Color:           newPermitReq.Color,
			Make:            newPermitReq.Make,
			Model:           newPermitReq.Model,
			StartDate:       newPermitReq.StartDate,
			EndDate:         newPermitReq.EndDate,
			ExceptionReason: newPermitReq.ExceptionReason,
		}

		createdPermit, err := h.permitService.Create(actor, desiredPermit)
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

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.deleteOne: error getting access payload: %w", err))
			return
		}

		if err := h.permitService.Delete(actor, id); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted permit"})
	}
}

func (h permitHandler) edit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var editPermitReq models.PermitPatch
		if err := json.NewDecoder(r.Body).Decode(&editPermitReq); err != nil {
			respondError(w, r, Malformed("EditPermitReq"))
			return
		}
		if editPermitReq.ID == 0 {
			respondError(w, r, MissingIDField)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("permit_handler.edit: error getting access payload: %w", err))
			return
		}

		permit, err := h.permitService.Update(actor, editPermitReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, permit)
	}
}
