package blenderasset

import "math"

func isOne(v [3]float64) bool {
	return math.Abs(v[0]-1) < 1e-5 && math.Abs(v[1]-1) < 1e-5 && math.Abs(v[2]-1) < 1e-5
}
