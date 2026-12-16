package app

import (
	"fmt"

	"github.com/dannyvelas/parkspot-backend/errs"
)

// Expected is the closed set of business-rule outcomes app functions can return.
//
//sumtype:decl
type Expected interface {
	error
	expected() // unexported: only types in this package can implement Expected
}

type ResidentTwoActivePermits struct{}

func (ResidentTwoActivePermits) Error() string {
	return "resident has at least two active permits during that time"
}
func (ResidentTwoActivePermits) expected() {}

type ResidentForPermitDNE struct{}

func (ResidentForPermitDNE) Error() string { return "resident for permit does not exist" }
func (ResidentForPermitDNE) expected()     {}

type CarForPermitDNE struct{}

func (CarForPermitDNE) Error() string { return "car for permit does not exist" }
func (CarForPermitDNE) expected()     {}

type ResidentForCarDNE struct{}

func (ResidentForCarDNE) Error() string { return "resident for car does not exist" }
func (ResidentForCarDNE) expected()     {}

type ResidentForVisitorDNE struct{}

func (ResidentForVisitorDNE) Error() string { return "resident for visitor does not exist" }
func (ResidentForVisitorDNE) expected()     {}

type CarActivePermit struct{}

func (CarActivePermit) Error() string { return "car has at least one active permit during that time" }
func (CarActivePermit) expected()     {}

type PermitTooLong struct {
	MaxDays int
}

func (e PermitTooLong) Error() string {
	return fmt.Sprintf("permit length exceeds max of %d days", e.MaxDays)
}
func (PermitTooLong) expected() {}

type AlreadyExists struct {
	Resource string
}

func (e AlreadyExists) Error() string { return e.Resource + " already exists" }
func (AlreadyExists) expected()       {}

type EntityDaysTooLong struct {
	Entity      string
	AmtDaysUsed int
	MaxDays     int
}

func (e EntityDaysTooLong) Error() string {
	return fmt.Sprintf("%s has used %d of %d allowed parking days", e.Entity, e.AmtDaysUsed, e.MaxDays)
}
func (EntityDaysTooLong) expected() {}

type PermitPlusEntityDaysTooLong struct {
	Entity      string
	AmtDaysUsed int
	MaxDays     int
}

func (e PermitPlusEntityDaysTooLong) Error() string {
	return fmt.Sprintf("permit would push %s's used days to %d, over the %d day limit",
		e.Entity, e.AmtDaysUsed, e.MaxDays)
}
func (PermitPlusEntityDaysTooLong) expected() {}

type AllEditFieldsEmpty struct {
	Fields string
}

func (e AllEditFieldsEmpty) Error() string { return "all edit fields (" + e.Fields + ") are empty" }
func (AllEditFieldsEmpty) expected()       {}

type NotFound struct {
	Resource string
}

func (e NotFound) Error() string { return e.Resource + " not found" }
func (NotFound) expected()       {}

type Unauthorized struct {
	Message string // empty for the bare case
}

func (e Unauthorized) Error() string {
	if e.Message == "" {
		return "unauthorized"
	}
	return e.Message + " unauthorized"
}
func (Unauthorized) expected() {}

type InvalidFields struct {
	Message string
}

func (e InvalidFields) Error() string { return e.Message }
func (InvalidFields) expected()       {}

var (
	ErrResidentQuotaFieldsNil = errs.NewSentinel("ErrResidentQuotaFieldsNil", "resident's UnlimDays or AmtParkingDaysUsed is nil")
	ErrJWTGenerating          = errs.NewSentinel("ErrJWTGenerating", "error generating JWT")
	ErrGmailClient            = errs.NewSentinel("ErrGmailClient", "error constructing Gmail client")
	ErrSendingMail            = errs.NewSentinel("ErrSendingMail", "error sending mail via Gmail API")
)
