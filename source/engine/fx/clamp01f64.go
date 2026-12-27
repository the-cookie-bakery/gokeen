package fx

func clamp01f64(v float64) float64 {

	if v < 0 {
		return 0
	} else if v > 1 {
		return 1
	} else {
		return v
	}

}
