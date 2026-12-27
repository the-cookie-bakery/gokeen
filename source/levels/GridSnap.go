package levels

import "math"

func GridSnap(v float32) float32 {
	return float32(math.Round(float64(v/GridSize))) * GridSize
}
