package physics

import maths "gokeen/engine/mathematics"

func pointTriangleDistance(p, a, b, c maths.Vec3) (maths.Vec3, float32) {

	q := closestPointOnTriangle(p, a, b, c)
	d := p.Sub(q)
	return q, d.Length()

}
