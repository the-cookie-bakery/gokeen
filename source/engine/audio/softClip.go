package audio

import "math"

func softClip(v float32) float32 {
	// Gentle saturation keeps loud overlapping effects from clipping harshly.
	return float32(math.Tanh(float64(v * 1.15)))
}
