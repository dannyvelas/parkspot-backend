package app

import (
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

func createAdminValidator(admin models.Admin) error {
	var errors []string

	requireNonEmpty("id", admin.ID, &errors)

	formatIfPresent(admin.FirstName, nameFormatRe, "first name can only be alphabetic letters and spaces", &errors)
	requireNonEmpty("first name", admin.FirstName, &errors)

	formatIfPresent(admin.LastName, nameFormatRe, "last name can only be alphabetic letters and spaces", &errors)
	requireNonEmpty("last name", admin.LastName, &errors)

	formatIfPresent(admin.Email, emailFormatRe, "email must be a sequence of characters separated by an '@' character.", &errors)
	requireNonEmpty("email", admin.Email, &errors)

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
