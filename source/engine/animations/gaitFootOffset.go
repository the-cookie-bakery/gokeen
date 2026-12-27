package animations

import "math"

func gaitFootOffset(phase, stride, lift, stance float32) (zOff, liftY float32) {

	phase -= float32(math.Floor(float64(phase)))
	if phase < stance {

		s := phase / stance
		// Stance travels from front (-Z) to back (+Z) at ground speed.
		return -stride + 2*stride*s, 0

	}
	u := (phase - stance) / (1 - stance)
	// Swing arcs back to the front with a smooth lift.
	z := stride * float32(math.Cos(float64(math.Pi*u)))
	return z, lift * float32(math.Sin(float64(math.Pi*u)))

}
