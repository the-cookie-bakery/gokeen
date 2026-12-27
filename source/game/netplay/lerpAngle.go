package netplay

import maths "gokeen/engine/mathematics"

func lerpAngle(a, b, t float32) float32 {

	diff := b - a
	for diff > maths.Pi {
		diff -= 2 * maths.Pi
	}
	for diff < -maths.Pi {
		diff += 2 * maths.Pi
	}
	return a + diff*t

}
