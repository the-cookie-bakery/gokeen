package levels

import "math"

// GridRotationY reports whether a Y rotation is a multiple of 90 degrees.
func GridRotationY(degrees float32) bool {

	q := float64(degrees) / 90
	return math.Abs(q-math.Round(q)) <= float64(gridEpsilon)

}
