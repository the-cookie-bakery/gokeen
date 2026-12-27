package sfx

import "math"

func newBuffer(seconds float32) []float32 {

	n := int(math.Round(float64(seconds) * SampleRate))
	if n < 1 {
		n = 1
	}
	return make([]float32, n)

}
