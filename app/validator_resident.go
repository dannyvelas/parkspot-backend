package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

var phoneRule = fieldRule{regexp.MustCompile(`^\d{1,20}$`), "must be only numbers, at most 20"}

// residentFormatErrors checks that firstName, lastName, phone, and email are
// well-formed, skipping any that are empty.
func residentFormatErrors(resident models.Resident) []string {
	var errors []string

	formatIfPresent("first name", resident.FirstName, nameRule, &errors)
	formatIfPresent("last name", resident.LastName, nameRule, &errors)
	formatIfPresent("phone", resident.Phone, phoneRule, &errors)
	formatIfPresent("email", resident.Email, emailRule, &errors)

	return errors
}

func createResidentValidator(resident models.Resident) error {
	errors := residentFormatErrors(resident)

	requireNonEmpty("first name", resident.FirstName, &errors)
	requireNonEmpty("last name", resident.LastName, &errors)
	requireNonEmpty("phone", resident.Phone, &errors)
	requireNonEmpty("email", resident.Email, &errors)
	requireNonEmpty("password", resident.Password, &errors)

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}

func editResidentValidator(resident models.Resident) error {
	errors := residentFormatErrors(resident)

	if err := validateEditAmtDays(resident.AmtParkingDaysUsed); err != nil {
		errors = append(errors, err.Error())
	}

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
