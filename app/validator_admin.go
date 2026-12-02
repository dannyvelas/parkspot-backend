package app

import (
	"regexp"
	"strings"

	"github.com/dannyvelas/parkspot-backend/models"
)

type adminValidator struct {
	firstLastRe *regexp.Regexp
	emailRe     *regexp.Regexp
}

var createAdminValidator = adminValidator{
	regexp.MustCompile("^[A-Za-z ]+$"),
	regexp.MustCompile("^.+@.+$"),
}

func (v adminValidator) run(admin models.Admin) error {
	var errors []string

	if admin.ID == "" {
		errors = append(errors, "id cannot be empty")
	}
	if !v.firstLastRe.MatchString(admin.FirstName) {
		errors = append(errors, "first name can only be alphabetic letters and spaces")
	}
	if !v.firstLastRe.MatchString(admin.LastName) {
		errors = append(errors, "last name can only be alphabetic letters and spaces")
	}
	if !v.emailRe.MatchString(admin.Email) {
		errors = append(errors, "email must be a sequence of characters separated by an '@' character.")
	}

	if len(errors) != 0 {
		return InvalidFields{Message: strings.Join(errors, ". ")}
	}

	return nil
}
