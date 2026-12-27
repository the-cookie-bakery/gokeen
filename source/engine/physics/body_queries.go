package physics

import "math"
import maths "gokeen/engine/mathematics"

// raycastBody intersects a ray with one solid body approximation.
func raycastBody(ray maths.Ray, body *Body, max_dist float32) (Hit, bool) {
	switch body.Shape {
	case ShapeSphere:
		return raycastSphere(ray, body.Position, body.Radius, max_dist)
	case ShapeBox:
		return raycastAABB(ray, body.Bounds(), max_dist)
	default:
		capsule := body.Capsule()
		best := Hit{Distance: max_dist}
		found := false
		for i := 0; i < 5; i++ {

			t := float32(i) / 4
			center := capsule.A.Lerp(capsule.B, t)
			if hit, ok := raycastSphere(ray, center, capsule.Radius, best.Distance); ok == true {

				best = hit
				found = true
			}
		}

		return best, found
	}
}

// raycastSphere intersects a ray with a sphere.
func raycastSphere(ray maths.Ray, center maths.Vec3, radius, max_dist float32) (Hit, bool) {
	if radius <= 0 {

		return Hit{}, false
	}

	direction := ray.Direction
	if direction.LengthSquared() < 1e-8 {

		return Hit{}, false
	}

	oc := ray.Origin.Sub(center)
	b := oc.Dot(direction)
	c := oc.Dot(oc) - radius*radius
	discriminant := b*b - c
	if discriminant < 0 {

		return Hit{}, false
	}

	root := float32(math.Sqrt(float64(discriminant)))
	distance := -b - root
	if distance < 0 {

		distance = -b + root
	}

	if distance < 0 || distance > max_dist {

		return Hit{}, false
	}

	point := ray.At(distance)
	normal := point.Sub(center)
	if normal.LengthSquared() > 1e-8 {

		normal = normal.Normalize()
	}

	return Hit{Distance: distance, Point: point, Normal: normal}, true
}

// raycastAABB intersects a ray with an axis-aligned box.
func raycastAABB(ray maths.Ray, box maths.AABB, max_dist float32) (Hit, bool) {
	direction := ray.Direction
	t_min := float32(0)
	t_max := max_dist
	normal := maths.Vec3{}
	axes := [3][2]float32{
		{ray.Origin.X, direction.X},
		{ray.Origin.Y, direction.Y},
		{ray.Origin.Z, direction.Z},
	}
	mins := [3]float32{box.Min.X, box.Min.Y, box.Min.Z}
	maxs := [3]float32{box.Max.X, box.Max.Y, box.Max.Z}
	for axis := 0; axis < 3; axis++ {

		origin := axes[axis][0]
		dir := axes[axis][1]
		if float32(math.Abs(float64(dir))) < 1e-8 {

			if origin < mins[axis] || origin > maxs[axis] {

				return Hit{}, false
			}

			continue
		}

		inv := 1 / dir
		t1 := (mins[axis] - origin) * inv
		t2 := (maxs[axis] - origin) * inv
		sign := float32(-1)
		if t1 > t2 {

			t1, t2 = t2, t1
			sign = 1
		}

		if t1 > t_min {

			t_min = t1
			normal = axisNormal(axis, sign)
		}

		if t2 < t_max {

			t_max = t2
		}

		if t_min > t_max {

			return Hit{}, false
		}
	}

	if t_min < 0 || t_min > max_dist {

		return Hit{}, false
	}

	return Hit{Distance: t_min, Point: ray.At(t_min), Normal: normal}, true
}

// axisNormal returns a unit axis normal with the supplied sign.
func axisNormal(axis int, sign float32) maths.Vec3 {
	switch axis {
	case 0:
		return maths.V3(sign, 0, 0)
	case 1:
		return maths.V3(0, sign, 0)
	default:
		return maths.V3(0, 0, sign)
	}
}

// distanceToBody returns a coarse distance from a point to a body.
func distanceToBody(point maths.Vec3, body *Body) float32 {
	switch body.Shape {
	case ShapeBox:
		clamped := maths.V3(
			clampAxis(point.X, body.Position.X-body.HalfExtents.X, body.Position.X+body.HalfExtents.X),
			clampAxis(point.Y, body.Position.Y-body.HalfExtents.Y, body.Position.Y+body.HalfExtents.Y),
			clampAxis(point.Z, body.Position.Z-body.HalfExtents.Z, body.Position.Z+body.HalfExtents.Z),
		)
		return point.Distance(clamped)
	case ShapeSphere:
		return point.Distance(body.Position) - body.Radius
	default:
		capsule := body.Capsule()
		closest := closestPointOnSegment(point, capsule.A, capsule.B)
		return point.Distance(closest) - capsule.Radius
	}
}

// clampAxis clamps value into [minimum, maximum].
func clampAxis(value, minimum, maximum float32) float32 {
	if value < minimum {

		return minimum
	}

	if value > maximum {

		return maximum
	}

	return value
}

// closestPointOnSegment returns the closest point on segment a-b to p.
func closestPointOnSegment(p, a, b maths.Vec3) maths.Vec3 {
	ab := b.Sub(a)
	length_sq := ab.LengthSquared()
	if length_sq <= 1e-10 {

		return a
	}

	t := p.Sub(a).Dot(ab) / length_sq
	if t < 0 {

		t = 0
	}

	if t > 1 {

		t = 1
	}

	return a.Add(ab.Scale(t))
}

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

// capsuleBodyContact computes a push-out contact between a capsule and a solid
// body using sampled capsule points.
func capsuleBodyContact(capsule Capsule, body *Body) (Contact, bool) {
	var best Contact
	has_contact := false
	for i := 0; i < 5; i++ {

		t := float32(i) / 4
		sample := capsule.A.Lerp(capsule.B, t)
		contact, ok := pointBodyContact(sample, capsule.Radius, body)
		if ok == false {

			continue
		}

		if has_contact == false || contact.Depth > best.Depth {

			best = contact
			has_contact = true
		}
	}

	return best, has_contact
}

// pointBodyContact computes a contact for one capsule sample point.
func pointBodyContact(point maths.Vec3, radius float32, body *Body) (Contact, bool) {
	switch body.Shape {
	case ShapeBox:
		clamped := maths.V3(
			clampAxis(point.X, body.Position.X-body.HalfExtents.X, body.Position.X+body.HalfExtents.X),
			clampAxis(point.Y, body.Position.Y-body.HalfExtents.Y, body.Position.Y+body.HalfExtents.Y),
			clampAxis(point.Z, body.Position.Z-body.HalfExtents.Z, body.Position.Z+body.HalfExtents.Z),
		)
		delta := point.Sub(clamped)
		distance := delta.Length()
		if distance >= radius {

			return Contact{}, false
		}

		normal := delta
		if distance > 1e-6 {

			normal = delta.Scale(1 / distance)
		} else {

			normal = maths.V3(0, 1, 0)
		}

		return Contact{Point: clamped, Normal: normal, Depth: radius - distance}, true
	default:
		var center maths.Vec3
		if body.Shape == ShapeSphere {

			center = body.Position
		} else {

			capsule := body.Capsule()
			center = closestPointOnSegment(point, capsule.A, capsule.B)
		}

		body_radius := body.Radius
		if body.Shape == ShapeCapsule {

			body_radius = body.Capsule().Radius
		}

		delta := point.Sub(center)
		distance := delta.Length()
		combined := radius + body_radius
		if distance >= combined {

			return Contact{}, false
		}

		normal := delta
		if distance > 1e-6 {

			normal = delta.Scale(1 / distance)
		} else {

			normal = maths.V3(0, 1, 0)
		}

		return Contact{Point: center.Add(normal.Scale(body_radius)), Normal: normal, Depth: combined - distance}, true
	}
}
