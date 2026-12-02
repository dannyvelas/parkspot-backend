package app

import "regexp"

var (
	nameFormatRe  = regexp.MustCompile("^[A-Za-z ]+$")
	emailFormatRe = regexp.MustCompile("^.+@.+$")
)

func validateEditAmtDays(amtDays *int) error {
	if amtDays == nil {
		return nil
	}

	if *amtDays < 0 {
		return InvalidFields{Message: "amtDays cannot be lower than 0"}
	}

	return nil
}

// formatIfPresent treats an empty value as absent, not malformed; presence is a
// separate rule, enforced only where a field is required.
func formatIfPresent(value string, re *regexp.Regexp, errMsg string, errors *[]string) {
	if value != "" && !re.MatchString(value) {
		*errors = append(*errors, errMsg)
	}
}

func requireNonEmpty(field, value string, errors *[]string) {
	if value == "" {
		*errors = append(*errors, field+" cannot be empty")
	}
}
