package camera

import maths "gokeen/engine/mathematics"

// ProjectionKind selects the camera projection model.
type ProjectionKind string

const (
	ProjectionPerspective  ProjectionKind = "perspective"
	ProjectionOrthographic ProjectionKind = "orthographic"
)

// Projection stores projection parameters independent of a rendering backend.
type Projection struct {
	Kind        ProjectionKind
	FieldOfView float32
	Near        float32
	Far         float32
	OrthoHeight float32
}

// DefaultPerspective returns a sane perspective projection.
func DefaultPerspective() Projection {
	return Projection{
		Kind:        ProjectionPerspective,
		FieldOfView: 75 * maths.DegToRad,
		Near:        0.05,
		Far:         250,
	}
}

// Matrix builds the projection matrix for the given aspect ratio.
func (p Projection) Matrix(aspect float32) maths.Mat4 {
	if aspect <= 0 {

		aspect = 1
	}

	near := p.Near
	if near <= 0 {

		near = 0.05
	}

	far := p.Far
	if far <= near {

		far = near + 100
	}

	if p.Kind == ProjectionOrthographic {

		height := p.OrthoHeight
		if height <= 0 {

			height = 2
		}

		half_height := height * 0.5
		half_width := half_height * aspect
		return maths.OrthographicRH(-half_width, half_width, -half_height, half_height, near, far)
	}

	fov := p.FieldOfView
	if fov <= 0 {

		fov = 75 * maths.DegToRad
	}

	return maths.PerspectiveRH(fov, aspect, near, far)
}
