package errs

import (
	"fmt"
	"net/http"
)

var (
	Unauthorized = NewAPIErr(http.StatusUnauthorized, "unauthorized")
)

func NewUnauthorized(message string) *APIErr {
	return &APIErr{http.StatusUnauthorized, fmt.Errorf("%s %w", message, Unauthorized)}
}

func EmptyFields(fields string) *APIErr {
	return NewAPIErr(http.StatusBadRequest, "One or more missing fields: "+fields)
}

func InvalidFields(fields string) *APIErr {
	return NewAPIErr(http.StatusBadRequest, "One or more invalid fields: "+fields)
}
