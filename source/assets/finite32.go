package assets

import "math"

func finite32(v float32) bool {

	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)

}
