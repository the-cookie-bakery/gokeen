package animations

// SmoothStep applies a smooth ease-in/out to a 0..1 fade weight.
func SmoothStep(t float32) float32 {

	if t <= 0 {
		return 0
	} else if t >= 1 {
		return 1
	} else {
		return t * t * (3 - 2*t)
	}

}
