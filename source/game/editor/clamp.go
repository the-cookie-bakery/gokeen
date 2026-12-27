package editor

// clamp restricts value to [minimum, maximum].
func clamp(value, minimum, maximum float32) float32 {

	if value < minimum {
		return minimum
	} else if value > maximum {
		return maximum
	} else {
		return value
	}

}
