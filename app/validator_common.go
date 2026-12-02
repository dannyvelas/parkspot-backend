package app

func validateEditAmtDays(amtDays *int) error {
	if amtDays == nil {
		return nil
	}

	if *amtDays < 0 {
		return InvalidFields{Message: "amtDays cannot be lower than 0"}
	}

	return nil
}
