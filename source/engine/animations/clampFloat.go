package animations

func clampFloat(v, lo, hi float32) float32 {

	if v < lo {
		return lo
	} else if v > hi {
		return hi
	} else {
		return v
	}

}
