package ui

// float32Sqrt is a tiny local helper to avoid pulling math into hot draw code
// call sites that only need this one operation.
func float32Sqrt(v float32) float32 {

	if v > 0 {
		// Newton iteration is enough for line thickness normalization.
		x := v
		for i := 0; i < 12; i++ {
			x = 0.5 * (x + v/x)
		}
		return x

	} else {
		return 0
	}

}
