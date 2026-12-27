package arena

func clamp01Value(v float32) float32 {

	if v < 0 {
		return 0
	} else if v > 1 {
		return 1
	} else {
		return v
	}

}
