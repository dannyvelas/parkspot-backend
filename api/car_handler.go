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

type carHandler struct {
	carService app.CarService
}

func newCarHandler(carService app.CarService) carHandler {
	return carHandler{
		carService: carService,
	}
}

func (h carHandler) get() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limit := util.ToPosInt(r.URL.Query().Get("limit"))
		page := util.ToPosInt(r.URL.Query().Get("page"))
		reversed := util.ToBool(r.URL.Query().Get("reversed"))
		search := r.URL.Query().Get("search")

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.get: error getting access payload: %w", err))
			return
		}

		filter := models.CarFilter{Search: search}
		pagination := app.Pagination{Limit: limit, Page: page, Reversed: reversed}
		carsWithMetadata, err := h.carService.GetAll(actor, filter, pagination)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, carsWithMetadata)
	}
}

func (h carHandler) deleteOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		if !util.IsUUIDV4(id) {
			respondError(w, r, IDNotUUID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.deleteOne: error getting access payload: %w", err))
			return
		}

		if err := h.carService.Delete(actor, id); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted car"})
	}
}

func (h carHandler) getOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.getOne: error getting access payload: %w", err))
			return
		}

		id := chi.URLParam(r, "id")
		if !util.IsUUIDV4(id) {
			respondError(w, r, IDNotUUID)
			return
		}

		car, err := h.carService.GetOne(actor, id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, car)
	}
}

func (h carHandler) edit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var editCarReq models.CarPatch
		if err := json.NewDecoder(r.Body).Decode(&editCarReq); err != nil {
			respondError(w, r, Malformed("EditCarReq"))
			return
		}
		if !util.IsUUIDV4(editCarReq.ID) {
			respondError(w, r, IDNotUUID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.edit: error getting access payload: %w", err))
			return
		}

		car, err := h.carService.Update(actor, editCarReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, car)
	}
}

func (h carHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID           string `json:"id"`
			ResidentID   string `json:"residentID"`
			LicensePlate string `json:"licensePlate"`
			Color        string `json:"color"`
			Make         string `json:"make"`
			Model        string `json:"model"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			respondError(w, r, Malformed("New Car Request"))
			return
		}
		if req.ID != "" && !util.IsUUIDV4(req.ID) {
			respondError(w, r, IDNotUUID)
			return
		}
		if req.ResidentID != "" && !models.IsResidentID(req.ResidentID) {
			respondError(w, r, InvalidResID)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.create: error getting access payload: %w", err))
			return
		}

		desiredCar := models.Car{
			ID:           req.ID,
			ResidentID:   req.ResidentID,
			LicensePlate: req.LicensePlate,
			Color:        req.Color,
			Make:         req.Make,
			Model:        req.Model,
		}

		car, err := h.carService.Create(actor, desiredCar)
		if err != nil {
			respondError(w, r, err)
			return
		}
		respondJSON(w, r, http.StatusOK, car)
	}
}

func (h carHandler) getOfResident() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		residentID := chi.URLParam(r, "id")
		if residentID == "" {
			respondError(w, r, MissingIDField)
			return
		}

		actor, err := ctxGetAccessPayload(r.Context())
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.getOfResident: error getting access payload: %w", err))
			return
		}

		filter := models.CarFilter{ResidentID: util.ToPtr(residentID)}
		cars, err := h.carService.GetAll(actor, filter, app.Pagination{})
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, cars)
	}
}
