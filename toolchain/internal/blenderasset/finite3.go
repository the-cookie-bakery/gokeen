package blenderasset

import "math"

func finite3(v [3]float32) bool {
	return !math.IsNaN(float64(v[0])) && !math.IsInf(float64(v[0]), 0) &&
		!math.IsNaN(float64(v[1])) && !math.IsInf(float64(v[1]), 0) &&
		!math.IsNaN(float64(v[2])) && !math.IsInf(float64(v[2]), 0)
}
