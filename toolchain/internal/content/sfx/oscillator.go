package sfx

import "math"

func oscillator(kind waveKind, phase float64) float64 {

	frac := phase - math.Floor(phase)
	switch kind {

	case waveSine:
		return math.Sin(2 * math.Pi * frac)

	case waveSquare:
		if frac >= 0.5 {
			return -1
		} else {
			return 1
		}

	case waveSaw:
		return 2*frac - 1

	case waveTriangle:
		if frac >= 0.5 {
			return 3 - 4*frac
		} else {
			return 4*frac - 1
		}

	default:
		return 0

	}

}
