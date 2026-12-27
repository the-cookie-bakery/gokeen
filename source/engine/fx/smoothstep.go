package fx

func smoothstep(a, b, x float64) float64 {

	if a == b {

		if x >= a {
			return 1
		} else {
			return 0
		}

	}
	if a > b {
		// Reversed edges describe a shape that is solid near the centre and
		// fades out toward b (e.g. smoothstep(radius, 0, dist)).
		return 1 - smoothstep(b, a, x)
	} else if x <= a {
		return 0
	} else if x >= b {
		return 1
	} else {

		t := (x - a) / (b - a)
		return t * t * (3 - 2*t)

	}

}
