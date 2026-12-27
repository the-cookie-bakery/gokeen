package physics

import maths "gokeen/engine/mathematics"

// closestPointOnSegment returns the closest point on segment a-b to p.
func closestPointOnSegment(p, a, b maths.Vec3) maths.Vec3 {

	ab := b.Sub(a)
	length_sq := ab.LengthSquared()
	if length_sq > 1e-10 {

		t := p.Sub(a).Dot(ab) / length_sq
		if t < 0 {

			t = 0
		}

		if t > 1 {

			t = 1
		}

		return a.Add(ab.Scale(t))

	} else {
		return a
	}

}
