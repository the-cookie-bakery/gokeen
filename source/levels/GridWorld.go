package levels

import "math"

func GridWorld(v float32) bool {
	return math.Abs(float64(v-GridSnap(v))) <= gridEpsilon
}
