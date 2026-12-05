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

type visitorHandler struct {
	visitorService app.VisitorService
}

func newVisitorHandler(visitorService app.VisitorService) visitorHandler {
	return visitorHandler{
		visitorService: visitorService,
	}
}

func (h visitorHandler) get(status models.Status) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := util.ToPosInt(r.URL.Query().Get("limit"))
		page := util.ToPosInt(r.URL.Query().Get("page"))
		search := r.URL.Query().Get("search")

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("visitor_handler.get: error getting access payload: %w", err))
			return
		}

		filter := models.VisitorFilter{Status: status, Search: search}
		pagination := app.Pagination{Limit: limit, Page: page}
		visitorsWithMetadata, err := h.visitorService.Get(actor, filter, pagination)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, visitorsWithMetadata)
	}
}

func (h visitorHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ResidentID   string     `json:"residentID"`
			FirstName    string     `json:"firstName"`
			LastName     string     `json:"lastName"`
			Relationship string     `json:"relationship"`
			AccessStart  time.Time  `json:"accessStart"`
			AccessEnd    *time.Time `json:"accessEnd"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, r, Malformed("New Visitor Request"))
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("visitor_handler.create: error getting access payload: %w", err))
			return
		}

		desiredVisitor := models.Visitor{
			ResidentID:   req.ResidentID,
			FirstName:    req.FirstName,
			LastName:     req.LastName,
			Relationship: req.Relationship,
			AccessStart:  req.AccessStart,
			AccessEnd:    req.AccessEnd,
		}

		visitor, err := h.visitorService.Create(actor, desiredVisitor)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, visitor)
	}
}

func (h visitorHandler) deleteOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !util.IsUUIDV4(id) {
			respondError(w, r, IDNotUUID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("visitor_handler.deleteOne: error getting access payload: %w", err))
			return
		}

		if err := h.visitorService.Delete(actor, id); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted visitor"})
	}
}
