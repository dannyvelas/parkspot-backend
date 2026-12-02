package api

import (
	"github.com/dannyvelas/parkspot-backend/app"
	"github.com/dannyvelas/parkspot-backend/errs"
)

func BadRequest(message string) app.InvalidFields { return app.InvalidFields{Message: message} }

func Malformed(payload string) app.InvalidFields {
	return app.InvalidFields{Message: payload + " malformed"}
}

var (
	MissingIDField = app.InvalidFields{Message: "ID field is required but missing"}
	IDNotUUID      = app.InvalidFields{Message: "ID field is not a UUID"}
	InvalidResID   = app.InvalidFields{Message: "ResidentID must start be a 'B' or a 'T', followed by 7 numbers"}
)

var (
	ErrAccessPayloadNotInContext = errs.NewSentinel(
		"ErrAccessPayloadNotInContext", "access payload: key not found in context",
	)
	ErrAccessPayloadWrongType = errs.NewSentinel(
		"ErrAccessPayloadWrongType", "access payload: value in context is not of type app.AccessPayload",
	)
)
