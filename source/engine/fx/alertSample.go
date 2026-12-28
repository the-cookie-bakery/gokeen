package fx

import "math"

// Match the twelve points and inset ink border of tools/common/support/alert.py.
// v increases upwards on camera-facing particle quads.
func alertSample(u, v float64) (float64, float64, float64, float64) {

	const angle = math.Pi / 12
	theta := math.Abs(math.Remainder(math.Atan2(v, u), 2*angle))
	radius := .98 * .67 * math.Sin(angle) / (.67*math.Sin(angle-theta) + .98*math.Sin(theta))
	r := math.Hypot(u, v)
	if r > radius {
		return 0, 0, 0, 0
	} else if r > .84*radius {
		return 1, .025, .018, .045
	} else if (v >= -.12 && v <= .44 && math.Abs(u) < .09+.05*(v+.12)/.56) || math.Hypot(u, v+.34) < .11 {
		return 1, 1, .015, .01
	}
	return 1, 1, 1, 1

}
