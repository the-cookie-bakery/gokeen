package render

import maths "gokeen/engine/mathematics"

// Light is one scene light source.
type Light struct {
	Type      LightType
	Position  maths.Vec3
	Direction maths.Vec3
	Color     [3]float32
	Intensity float32
	Range     float32
	InnerCone float32
	OuterCone float32
}
