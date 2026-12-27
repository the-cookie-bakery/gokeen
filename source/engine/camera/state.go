package camera

import maths "gokeen/engine/mathematics"

// State is the complete camera pose and projection for one view.
type State struct {
	Eye        maths.Vec3
	Target     maths.Vec3
	Up         maths.Vec3
	Projection Projection
}

// DefaultState returns a valid forward-looking camera state.
func DefaultState() State {
	return State{
		Eye:        maths.V3(0, 0, 0),
		Target:     maths.V3(0, 0, -1),
		Up:         maths.V3(0, 1, 0),
		Projection: DefaultPerspective(),
	}
}

// View returns the camera view matrix.
func (s State) View() maths.Mat4 {
	up := s.Up
	if up.LengthSquared() < 1e-8 {

		up = maths.V3(0, 1, 0)
	}

	return maths.LookAtRH(s.Eye, s.Target, up)
}

// ViewProjection returns the combined projection and view matrices.
func (s State) ViewProjection(aspect float32) maths.Mat4 {
	return s.Projection.Matrix(aspect).Mul(s.View())
}

// Forward returns the normalized view direction.
func (s State) Forward() maths.Vec3 {
	direction := s.Target.Sub(s.Eye)
	if direction.LengthSquared() < 1e-8 {

		return maths.V3(0, 0, -1)
	}

	return direction.Normalize()
}

// Lerp interpolates two camera states at parameter t.
func (s State) Lerp(to State, t float32) State {
	if t <= 0 {

		return s
	}

	if t >= 1 {

		return to
	}

	return State{
		Eye:    s.Eye.Lerp(to.Eye, t),
		Target: s.Target.Lerp(to.Target, t),
		Up:     s.Up.Lerp(to.Up, t).Normalize(),
		Projection: Projection{
			Kind:        to.Projection.Kind,
			FieldOfView: s.Projection.FieldOfView + (to.Projection.FieldOfView-s.Projection.FieldOfView)*t,
			Near:        s.Projection.Near + (to.Projection.Near-s.Projection.Near)*t,
			Far:         s.Projection.Far + (to.Projection.Far-s.Projection.Far)*t,
			OrthoHeight: s.Projection.OrthoHeight + (to.Projection.OrthoHeight-s.Projection.OrthoHeight)*t,
		},
	}
}
