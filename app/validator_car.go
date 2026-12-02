package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

var (
	licensePlateRule = fieldRule{regexp.MustCompile("^[A-Za-z0-9]{1,8}$"), "can only be letters or numbers, up to 8 characters"}
	colorRule        = fieldRule{regexp.MustCompile("^[A-Za-z]+$"), "must be one word only letters"}
	makeModelRule    = fieldRule{regexp.MustCompile("^[A-Za-z0-9 -]+$"), "can only have spaces, letters, numbers, and dashes"}
)

// carFields groups a car's four format-checked fields, so callers can't mix up
// four bare string arguments in the wrong order.
type carFields struct {
	licensePlate string
	color        string
	make         string
	model        string
}

// carFormatErrors checks that licensePlate, color, make, and model are well-formed,
// skipping any that are empty.
func carFormatErrors(fields carFields) []string {
	var errors []string

	formatIfPresent("licensePlate", fields.licensePlate, licensePlateRule, &errors)
	formatIfPresent("color", fields.color, colorRule, &errors)
	formatIfPresent("make", fields.make, makeModelRule, &errors)
	formatIfPresent("model", fields.model, makeModelRule, &errors)

	return errors
}

func createCarValidator(car models.Car) error {
	errors := carFormatErrors(carFields{
		licensePlate: car.LicensePlate,
		color:        car.Color,
		make:         car.Make,
		model:        car.Model,
	})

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
	errors := carFormatErrors(carFields{
		licensePlate: car.LicensePlate,
		color:        car.Color,
		make:         car.Make,
		model:        car.Model,
	})

	if err := validateEditAmtDays(car.AmtParkingDaysUsed); err != nil {
		errors = append(errors, err.Error())
	}

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
