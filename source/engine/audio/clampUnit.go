package audio

func clampUnit(v float32) float32 {

	if v > 1 {
		return 1
	} else if v < -1 {
		return -1
	} else {
		return v
	}

}
