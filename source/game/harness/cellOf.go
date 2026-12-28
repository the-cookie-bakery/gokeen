package gameharness

import "math"

func cellOf(value float32) (int, bool) {

	rounded := math.Round(float64(value))
	if math.Abs(float64(value)-rounded) <= 0.001 {
		return int(rounded), true
	} else {
		return 0, false
	}

}
