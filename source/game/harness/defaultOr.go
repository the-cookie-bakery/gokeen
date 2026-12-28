package gameharness

func defaultOr(value, fallback []string) []string {

	if len(value) != 0 {
		return value
	} else {
		return fallback
	}

}
