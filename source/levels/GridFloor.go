package levels

import "math"

// GridFloor returns the minimum corner of the grid cell containing v.
func GridFloor(v float32) float32 {
	return float32(math.Floor(float64(v/GridSize))) * GridSize
}
