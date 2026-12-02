package app

import (
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

type visitorValidator struct{}

var createVisitorValidator = visitorValidator{}

func (v visitorValidator) run(visitor models.Visitor) error {
	var errors []string

	if visitor.FirstName == "" {
		errors = append(errors, "firstName cannot be empty")
	}
	if visitor.LastName == "" {
		errors = append(errors, "lastName cannot be empty")
	}
	if visitor.Relationship == "" {
		errors = append(errors, "relationship cannot be empty")
	} else if visitor.Relationship != "fam/fri" && visitor.Relationship != "contractor" {
		errors = append(errors, "relationship must be either \"fam/fri\" or \"contractor\"")
	}
	if visitor.AccessStart.IsZero() {
		errors = append(errors, "accessStart cannot be empty")
	}
	if visitor.AccessEnd.IsZero() {
		errors = append(errors, "accessEnd cannot be empty")
	}
	if !visitor.AccessStart.IsZero() && !visitor.AccessEnd.IsZero() {
		if visitor.AccessStart.After(visitor.AccessEnd) {
			errors = append(errors, "accessStart cannot be after accessEnd")
		}
		if visitor.AccessStart.Equal(visitor.AccessEnd) {
			errors = append(errors, "accessStart cannot be equal to accessEnd")
		}
		if visitor.AccessEnd.After(models.EndOfTime) {
			errors = append(errors, "accessEnd cannot be after 9999/12/31")
		}
	}

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
