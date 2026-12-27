package physics

import maths "gokeen/engine/mathematics"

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
		if distance < radius {

			normal := delta
			if distance > 1e-6 {

				normal = delta.Scale(1 / distance)
			} else {

				normal = maths.V3(0, 1, 0)
			}

			return Contact{Point: clamped, Normal: normal, Depth: radius - distance}, true

		} else {
			return Contact{}, false
		}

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
		if distance < combined {

			normal := delta
			if distance > 1e-6 {

				normal = delta.Scale(1 / distance)
			} else {

				normal = maths.V3(0, 1, 0)
			}

			return Contact{Point: center.Add(normal.Scale(body_radius)), Normal: normal, Depth: combined - distance}, true

		} else {
			return Contact{}, false
		}

	}
}
