package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/errs"
	"github.com/rs/zerolog/log"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type message struct {
	Message string `json:"message"`
}

func respondJSON(w http.ResponseWriter, r *http.Request, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		unhandledErrorsTotal.WithLabelValues(routePattern(r), errorLabel(err)).Inc()
		w.WriteHeader(http.StatusInternalServerError)
		log.Error().Msgf("Error encoding response: %s", err)

		if _, err := io.WriteString(w, "Internal Server Error"); err != nil {
			log.Error().Msgf("Error sending Internal Server Error response: %q", err)
		}
	}
}

func respondError(w http.ResponseWriter, r *http.Request, err error) {
	var exp app.Expected
	if errors.As(err, &exp) {
		if status, msg, ok := expectedResponse(exp); ok {
			respondJSON(w, r, status, msg)
			return
		}
		// exp matched app.Expected but expectedResponse has no case for its concrete type: a variant was added without a matching branch here.
		// Fall through and treat it like any other unhandled error.
	}

	var apiErr *errs.APIErr
	if !errors.As(err, &apiErr) {
		unhandledErrorsTotal.WithLabelValues(routePattern(r), errorLabel(err)).Inc()
		log.Error().Msg(err.Error())
		respondJSON(w, r, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	respondJSON(w, r, apiErr.StatusCode, apiErr.Error())
}

// expectedResponse maps each app.Expected variant to the HTTP status code and user-facing message for it
func expectedResponse(exp app.Expected) (statusCode int, message string, ok bool) {
	switch e := exp.(type) {
	case app.ResidentTwoActivePermits:
		return http.StatusBadRequest, "Cannot create a permit during these dates" +
			" because this resident has at least two active permits during that time.", true

	case app.ResidentForPermitDNE:
		return http.StatusBadRequest, "Users must have a registered account to request a guest parking" +
			" permit. Please create their account before requesting their permit.", true

	case app.CarForPermitDNE:
		return http.StatusBadRequest, "The car that you chose for this permit does not" +
			" exist. Please create or choose another car.", true

	case app.ResidentForCarDNE:
		return http.StatusBadRequest, "The resident that you chose for this car does not" +
			" exist. Please create their account before adding their car.", true

	case app.CarActivePermit:
		return http.StatusBadRequest, "Cannot create a permit during these dates" +
			" because this car has at least one active permit during that time.", true

	case app.PermitTooLong:
		return http.StatusBadRequest, fmt.Sprintf("Error: Requests cannot be longer than %d days,"+
			" unless there is an exception."+
			"\nIf this resident wants their guest to park for more than %d days, they"+
			" can apply for another request once that one expires.",
			e.MaxDays, e.MaxDays), true

	case app.AlreadyExists:
		return http.StatusBadRequest, e.Resource + " already exists", true

	case app.AllEditFieldsEmpty:
		return http.StatusBadRequest, fmt.Sprintf("All edit fields (%s) cannot be empty", e.Fields), true

	case app.NotFound:
		return http.StatusNotFound, e.Resource + " not found", true

	case app.InvalidFields:
		return http.StatusBadRequest, e.Message, true

	case app.Unauthorized:
		return http.StatusUnauthorized, e.Error(), true

	case app.EntityDaysTooLong:
		entityLower := cases.Lower(language.English).String(e.Entity)
		entityTitle := cases.Title(language.English).String(e.Entity)
		return http.StatusBadRequest, fmt.Sprintf("Error: This %s has used parking permits that have lasted"+
			" a combined total of %d days."+
			"\n%ss are allowed maximum %d days of parking passes, unless there is an exception."+
			"\nThis %s must wait until next year to give out new parking passes.",
			entityLower, e.AmtDaysUsed,
			entityTitle, e.MaxDays,
			entityLower), true

	case app.PermitPlusEntityDaysTooLong:
		entityLower := cases.Lower(language.English).String(e.Entity)
		return http.StatusBadRequest, fmt.Sprintf("Error: This request would exceed the %s's"+
			" yearly guest parking pass limit of %d days."+
			"\nThis %s has given out parking permits for a total of %d days."+
			"\nThis %s can give out max %d more day(s) before reaching their limit."+
			"\nThis %s can only give more permits if they have unlimited days or if"+
			" their requested permites are exceptions",
			entityLower, e.MaxDays,
			entityLower, e.AmtDaysUsed,
			entityLower, e.MaxDays-e.AmtDaysUsed,
			entityLower), true

	default:
		return 0, "", false
	}
}

// routePattern returns chi's route pattern (e.g. "/api/permit/{id}"). Safe to fall back to the raw path here since this only ever runs for errors on routes that already matched.
func routePattern(r *http.Request) string {
	return routePatternOr(r, r.URL.Path)
}

func errorLabel(err error) string {
	var sentinel *errs.Sentinel
	if errors.As(err, &sentinel) {
		return sentinel.Label()
	}
	return "unknown"
}
