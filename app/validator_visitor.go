package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

var relationshipRule = fieldRule{regexp.MustCompile(`^(fam/fri|contractor)$`), "must be either \"fam/fri\" or \"contractor\""}

func visitorFormatErrors(visitor models.Visitor) []string {
	var errors []string

	formatIfPresent("relationship", visitor.Relationship, relationshipRule, &errors)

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

	return errors
}

func createVisitorValidator(visitor models.Visitor) error {
	errors := visitorFormatErrors(visitor)

	requireNonEmpty("firstName", visitor.FirstName, &errors)
	requireNonEmpty("lastName", visitor.LastName, &errors)
	requireNonEmpty("relationship", visitor.Relationship, &errors)
	if visitor.AccessStart.IsZero() {
		errors = append(errors, "accessStart cannot be empty")
	}
	if visitor.AccessEnd.IsZero() {
		errors = append(errors, "accessEnd cannot be empty")
	}

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
