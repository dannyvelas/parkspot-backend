package storage

import (
	"fmt"

	"github.com/dannyvelas/parkspot-backend/errs"
)

var (
	ErrNotFound                     = errs.NewSentinel("ErrNotFound", "not found")
	ErrReferenceNotFound            = errs.NewSentinel("ErrReferenceNotFound", "referenced row not found")
	ErrAlreadyExists                = errs.NewSentinel("ErrAlreadyExists", "already exists")
	ErrCarActivePermit              = errs.NewSentinel("ErrCarActivePermit", "car has an active permit during that time")
	ErrResidentDaysExceeded         = errs.NewSentinel("ErrResidentDaysExceeded", "resident would exceed allowed parking days")
	ErrResidentTooManyActivePermits = errs.NewSentinel("ErrResidentTooManyActivePermits", "resident has too many active permits during that time")

	ErrDBConnecting      = errs.NewSentinel("ErrDBConnecting", "error connecting to database")
	ErrDBQuery           = errs.NewSentinel("ErrDBQuery", "error querying database")
	ErrDBQueryScanOneRow = errs.NewSentinel("ErrDBQueryScanOneRow", "error when querying and scanning one row in database")
	ErrDBExec            = errs.NewSentinel("ErrDBExec", "error executing database command")
	ErrDBInvalidArg      = errs.NewSentinel("ErrDBInvalidArg", "invalid argument to database")
	ErrDBBuildingQuery   = errs.NewSentinel("ErrDBBuildingQuery", "error building database query")
	ErrDBGetRowsAffected = errs.NewSentinel("ErrDBGetRowsAffected", "error getting rows affected by database query")
	ErrDBPinging         = errs.NewSentinel("ErrDBPinging", "error pinging database")

	ErrUnsupportedStatus = errs.NewSentinel("ErrUnsupportedStatus", "status not supported by this repo")
)

func NewNotFound(resource string) error {
	return fmt.Errorf("%s %w", resource, ErrNotFound)
}

func NewReferenceNotFound(constraint string) error {
	return fmt.Errorf("%s %w", constraint, ErrReferenceNotFound)
}

func NewAlreadyExists(constraint string) error {
	return fmt.Errorf("%s %w", constraint, ErrAlreadyExists)
}

func NewCarActivePermit(constraint string) error {
	return fmt.Errorf("%s %w", constraint, ErrCarActivePermit)
}

type ResidentDaysExceeded struct {
	AmtDaysUsed int
}

func (e ResidentDaysExceeded) Error() string {
	return fmt.Sprintf("resident has used %d parking days: %s", e.AmtDaysUsed, ErrResidentDaysExceeded.Error())
}

func (e ResidentDaysExceeded) Unwrap() error {
	return ErrResidentDaysExceeded
}
