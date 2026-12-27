package viewmodel

import maths "gokeen/engine/mathematics"

func wrapAngle(a float32) float32 {

	for a > maths.Pi {
		a -= 2 * maths.Pi
	}
	for a < -maths.Pi {
		a += 2 * maths.Pi
	}
	return a

}
