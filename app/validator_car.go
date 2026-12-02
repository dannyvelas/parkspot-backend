package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

var (
	licensePlateFormatRe = regexp.MustCompile("^[A-Za-z0-9]+$")
	colorFormatRe        = regexp.MustCompile("^[A-Za-z]+$")
	makeModelFormatRe    = regexp.MustCompile("^[A-Za-z0-9 -]+$")
)

// carFormatErrors checks that licensePlate, color, make, and model are well-formed,
// skipping any that are empty. amtParkingDaysUsed is nil when not applicable (e.g. a
// permit's embedded car fields, which have no day count of their own).
func carFormatErrors(licensePlate, color, make, model string, amtParkingDaysUsed *int) []string {
	var errors []string

	formatIfPresent(licensePlate, licensePlateFormatRe, "licensePlate can only be letters or numbers", &errors)
	if len(licensePlate) > 8 {
		errors = append(errors, "licensePlate can be maximum 8 characters")
	}
	formatIfPresent(color, colorFormatRe, "color must be one word only letters", &errors)
	formatIfPresent(make, makeModelFormatRe, "make can only have spaces, letters, numbers, and dashes", &errors)
	formatIfPresent(model, makeModelFormatRe, "model can only have spaces, letters, numbers, and dashes", &errors)
	if err := validateEditAmtDays(amtParkingDaysUsed); err != nil {
		errors = append(errors, err.Error())
	}

	return errors
}

func createCarValidator(car models.Car) error {
	errors := carFormatErrors(car.LicensePlate, car.Color, car.Make, car.Model, car.AmtParkingDaysUsed)

	requireNonEmpty("licensePlate", car.LicensePlate, &errors)
	requireNonEmpty("color", car.Color, &errors)
	requireNonEmpty("make", car.Make, &errors)
	requireNonEmpty("model", car.Model, &errors)

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}

func editCarValidator(car models.Car) error {
	if errors := carFormatErrors(car.LicensePlate, car.Color, car.Make, car.Model, car.AmtParkingDaysUsed); len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
