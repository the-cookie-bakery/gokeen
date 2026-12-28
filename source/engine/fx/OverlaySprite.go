package fx

import maths "gokeen/engine/mathematics"

// OverlaySprite is rebuilt facing each camera, including portal views.
type OverlaySprite struct {
	Center maths.Vec3
	Radius float32
	Cell   uint8
}
