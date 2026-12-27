package maths

import "math"

func isFinite(v float32) bool {

	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)

}
