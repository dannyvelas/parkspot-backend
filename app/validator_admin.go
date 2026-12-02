package app

import (
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

// adminFormatErrors checks that firstName, lastName, and email are well-formed,
// skipping any that are empty.
func adminFormatErrors(admin models.Admin) []string {
	var errors []string

	formatIfPresent("first name", admin.FirstName, nameRule, &errors)
	formatIfPresent("last name", admin.LastName, nameRule, &errors)
	formatIfPresent("email", admin.Email, emailRule, &errors)

	return errors
}

func createAdminValidator(admin models.Admin) error {
	errors := adminFormatErrors(admin)

	requireNonEmpty("id", admin.ID, &errors)
	requireNonEmpty("first name", admin.FirstName, &errors)
	requireNonEmpty("last name", admin.LastName, &errors)
	requireNonEmpty("email", admin.Email, &errors)

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
