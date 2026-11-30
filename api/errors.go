package api

import (
	"net/http"

	"github.com/dannyvelas/parkspot-backend/errs"
)

func BadRequest(message string) *errs.APIErr {
	return errs.NewAPIErr(http.StatusBadRequest, message)
}

func Malformed(payload string) *errs.APIErr {
	return errs.NewAPIErr(http.StatusBadRequest, payload+" malformed")
}

var (
	MissingIDField = errs.NewAPIErr(http.StatusBadRequest, "ID field is required but missing")
	IDNotUUID      = errs.NewAPIErr(http.StatusBadRequest, "ID field is not a UUID")
	InvalidResID   = errs.NewAPIErr(http.StatusBadRequest, "ResidentID must start be a 'B' or a 'T', followed by 7 numbers")
)

var (
	ErrAccessPayloadNotInContext = errs.NewSentinel(
		"ErrAccessPayloadNotInContext", "access payload: key not found in context",
	)
	ErrAccessPayloadWrongType = errs.NewSentinel(
		"ErrAccessPayloadWrongType", "access payload: value in context is not of type app.AccessPayload",
	)
)
