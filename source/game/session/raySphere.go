package session

import maths "gokeen/engine/mathematics"
import "math"

func raySphere(origin, dir, center maths.Vec3, radius float32) (float32, bool) {

	oc := origin.Sub(center)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - radius*radius
	disc := b*b - c
	if disc >= 0 {

		sq := float32(math.Sqrt(float64(disc)))
		t := -b - sq
		if t < 0 {
			t = -b + sq
		}
		if t >= 0 {
			return t, true
		} else {
			return 0, false
		}

	} else {
		return 0, false
	}

}
