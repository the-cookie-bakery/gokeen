package physics

// ShapeKind selects the geometric approximation of a body.
type ShapeKind uint8

const (
	ShapeSphere ShapeKind = iota + 1
	ShapeCapsule
	ShapeBox
)
