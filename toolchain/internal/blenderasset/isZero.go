package blenderasset

import "math"

func isZero(v [3]float64) bool {
	return math.Abs(v[0]) < 1e-5 && math.Abs(v[1]) < 1e-5 && math.Abs(v[2]) < 1e-5
}
