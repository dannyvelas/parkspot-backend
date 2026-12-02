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

		carsWithMetadata, err := h.carService.GetAll(limit, page, reversed, search, residentID)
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

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.deleteOne: error getting access payload: %w", err))
			return
		}

		carToDelete, err := h.carService.GetOne(id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		if accessPayload.Role == models.ResidentRole && carToDelete.ResidentID != accessPayload.ID {
			respondError(w, r, errs.NewUnauthorized("resident cannot delete car of another resident"))
			return
		}

		if err := h.carService.Delete(id); err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, message{"Successfully deleted car"})
	}
}

func (h carHandler) getOne() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.getOne: error getting access payload: %w", err))
			return
		}

		id := chi.URLParam(r, "id")
		if !util.IsUUIDV4(id) {
			respondError(w, r, IDNotUUID)
			return
		}

		car, err := h.carService.GetOne(id)
		if err != nil {
			respondError(w, r, err)
			return
		}

		if accessPayload.Role == models.ResidentRole && car.ResidentID != accessPayload.ID {
			respondError(w, r, errs.NewUnauthorized("resident cannot view car of another resident"))
			return
		}

		respondJSON(w, r, http.StatusOK, car)
	}
}

func (h carHandler) edit() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var editCarReq models.Car
		if err := json.NewDecoder(r.Body).Decode(&editCarReq); err != nil {
			respondError(w, r, Malformed("EditCarReq"))
			return
		}
		if !util.IsUUIDV4(editCarReq.ID) {
			respondError(w, r, IDNotUUID)
			return
		}

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.edit(): error getting access payload: %w", err))
			return
		}

		carToEdit, err := h.carService.GetOne(editCarReq.ID)
		if err != nil {
			respondError(w, r, err)
			return
		}

		if accessPayload.Role == models.ResidentRole && carToEdit.ResidentID != accessPayload.ID {
			respondError(w, r, errs.NewUnauthorized("resident cannot edit car of another resident"))
			return
		}

		if accessPayload.Role == models.ResidentRole && editCarReq.AmtParkingDaysUsed != nil {
			respondError(w, r, errs.NewUnauthorized("resident cannot set amtParkingDaysUsed of a car"))
			return
		}

		car, err := h.carService.Update(editCarReq)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, car)
	}
}

func (h carHandler) create() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var desiredCar models.Car
		if err := json.NewDecoder(r.Body).Decode(&desiredCar); err != nil {
			respondError(w, r, Malformed("New Car Request"))
			return
		}

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.create(): error getting access payload: %w", err))
			return
		}

		if accessPayload.Role == models.ResidentRole {
			if desiredCar.ResidentID != "" && desiredCar.ResidentID != accessPayload.ID {
				respondError(w, r, errs.NewUnauthorized("resident cannot create car for another resident"))
				return
			}
			if desiredCar.ResidentID == "" {
				desiredCar.ResidentID = accessPayload.ID
			}
		}

		if desiredCar.ID != "" && !util.IsUUIDV4(desiredCar.ID) {
			respondError(w, r, IDNotUUID)
			return
		}
		if !models.IsResidentID(desiredCar.ResidentID) {
			respondError(w, r, InvalidResID)
			return
		}

		car, err := h.carService.Create(desiredCar)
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

		ctx := r.Context()
		accessPayload, err := ctxGetAccessPayload(ctx)
		if err != nil {
			respondError(w, r, fmt.Errorf("car_handler.getOfResident: error getting access payload: %w", err))
			return
		}

		if accessPayload.Role == models.ResidentRole && residentID != accessPayload.ID {
			respondError(w, r, errs.NewUnauthorized("resident cannot view cars of another resident"))
			return
		}

		cars, err := h.carService.GetAll(0, 0, false, "", residentID)
		if err != nil {
			respondError(w, r, err)
			return
		}

		respondJSON(w, r, http.StatusOK, cars)
	}
}
