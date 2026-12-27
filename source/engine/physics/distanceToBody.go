package physics

import maths "gokeen/engine/mathematics"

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
