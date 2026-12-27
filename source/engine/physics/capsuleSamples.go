package physics

import maths "gokeen/engine/mathematics"

func capsuleSamples(c Capsule) [5]maths.Vec3 {

	var out [5]maths.Vec3
	for i := 0; i < 5; i++ {

		t := float32(i) / 4
		out[i] = c.A.Lerp(c.B, t)

	}
	return out

}
