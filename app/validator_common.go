package app

import "regexp"

// fieldRule pairs a format with the message to report when a value doesn't match it,
// so the two can't drift apart across entities that share the rule.
type fieldRule struct {
	re  *regexp.Regexp
	msg string
}

var (
	nameRule  = fieldRule{regexp.MustCompile("^[A-Za-z ]+$"), "can only be alphabetic letters and spaces"}
	emailRule = fieldRule{regexp.MustCompile("^.+@.+$"), "must be a sequence of characters separated by an '@' character."}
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
func formatIfPresent(field, value string, rule fieldRule, errors *[]string) {
	if value != "" && !rule.re.MatchString(value) {
		*errors = append(*errors, field+" "+rule.msg)
	}
}

func requireNonEmpty(field, value string, errors *[]string) {
	if value == "" {
		*errors = append(*errors, field+" cannot be empty")
	}
}
