package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

var phoneFormatRe = regexp.MustCompile(`^\d{1,20}$`)

// residentFormatErrors checks that firstName, lastName, phone, email, and
// amtParkingDaysUsed are well-formed, skipping any that are empty.
func residentFormatErrors(resident models.Resident) []string {
	var errors []string

	formatIfPresent(resident.FirstName, nameFormatRe, "first name can only be alphabetic letters and spaces", &errors)
	formatIfPresent(resident.LastName, nameFormatRe, "last name can only be alphabetic letters and spaces", &errors)
	formatIfPresent(resident.Phone, phoneFormatRe, "phone must be only numbers, at most 20", &errors)
	formatIfPresent(resident.Email, emailFormatRe, "email must be a sequence of characters separated by an '@' character.", &errors)
	if err := validateEditAmtDays(resident.AmtParkingDaysUsed); err != nil {
		errors = append(errors, err.Error())
	}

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
	if errors := residentFormatErrors(resident); len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
