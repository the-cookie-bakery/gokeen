package physics

// clampAxis clamps value into [minimum, maximum].
func clampAxis(value, minimum, maximum float32) float32 {

	if value < minimum {
		return minimum
	} else if value > maximum {
		return maximum
	} else {
		return value
	}

}
