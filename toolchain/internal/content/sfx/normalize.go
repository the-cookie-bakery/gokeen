package sfx

func normalize(dst []float32, target float32) {

	peak := float32(0)
	for _, v := range dst {

		a := v
		if a < 0 {
			a = -a
		}
		if a > peak {
			peak = a
		}

	}
	if peak < 1e-6 {
		return
	}
	gain := target / peak
	for i := range dst {
		dst[i] *= gain
	}

}
