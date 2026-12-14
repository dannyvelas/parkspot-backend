package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/models"
	"github.com/dannyvelas/parkspot-backend/util"
	"github.com/go-chi/chi/v5"
)

type residentHandler struct {
	residentService app.ResidentService
}

func newResidentHandler(residentService app.ResidentService) residentHandler {
	return residentHandler{
		residentService: residentService,
	}
}

func (h residentHandler) getAll() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := util.ToPosInt(r.URL.Query().Get("limit"))
		page := util.ToPosInt(r.URL.Query().Get("page"))
		search := r.URL.Query().Get("search")

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("resident_handler.getAll: error getting access payload: %w", err))
			return
		}

		filter := models.ResidentFilter{Search: search}
		pagination := app.Pagination{Limit: limit, Page: page}
		residentsWithMetadata, err := h.residentService.GetAll(actor, filter, pagination)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respondJSON(w, r, http.StatusOK, residentsWithMetadata)
	}
}

func (h residentHandler) getOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if id == "" {
			respondError(w, r, MissingIDField)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("resident_handler.getOne: error getting access payload: %w", err))
			return
		}

		resident, err := h.residentService.GetOne(actor, id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, resident)
	}
}

func (h residentHandler) edit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var editResidentReq models.ResidentPatch
		if err := json.NewDecoder(r.Body).Decode(&editResidentReq); err != nil {
			respondError(w, r, Malformed("EditResidentReq"))
			return
		}

		if editResidentReq.ID == "" {
			respondError(w, r, MissingIDField)
			return
		}
		if !models.IsResidentID(editResidentReq.ID) {
			respondError(w, r, InvalidResID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("resident_handler.edit: error getting access payload: %w", err))
			return
		}

		resident, err := h.residentService.Update(actor, editResidentReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, resident)
	}
}

func (h residentHandler) deleteOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if id == "" {
			respondError(w, r, MissingIDField)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("resident_handler.deleteOne: error getting access payload: %w", err))
			return
		}

		if err := h.residentService.Delete(actor, id); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted resident"})
	}
}

func (h residentHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID        string `json:"id"`
			FirstName string `json:"firstName"`
			LastName  string `json:"lastName"`
			Phone     string `json:"phone"`
			Email     string `json:"email"`
			Password  string `json:"password"`
			UnlimDays *bool  `json:"unlimDays"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, r, Malformed("NewResidentReq"))
			return
		}
		if !models.IsResidentID(req.ID) {
			respondError(w, r, InvalidResID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("resident_handler.create: error getting access payload: %w", err))
			return
		}

		payload := models.Resident{
			ID:        req.ID,
			FirstName: req.FirstName,
			LastName:  req.LastName,
			Phone:     req.Phone,
			Email:     req.Email,
			Password:  req.Password,
			UnlimDays: req.UnlimDays,
		}

		createdRes, err := h.residentService.Create(actor, payload)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, createdRes)
	}
}
