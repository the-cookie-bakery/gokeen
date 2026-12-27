package physics

import maths "gokeen/engine/mathematics"

// bodyOverlapsCapsule reports whether a trigger body overlaps a capsule.
func bodyOverlapsCapsule(body *Body, capsule Capsule) bool {

	radius := capsule.Radius
	samples := [5]maths.Vec3{}
	for i := 0; i < 5; i++ {

		t := float32(i) / 4
		samples[i] = capsule.A.Lerp(capsule.B, t)

	}

	for _, sample := range samples {
		if distanceToBody(sample, body) <= radius {

			return true
		}
	}

	return false

}
