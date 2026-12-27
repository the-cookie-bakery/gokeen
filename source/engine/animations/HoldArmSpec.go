package animations

import maths "gokeen/engine/mathematics"

// HoldArmSpec maps the weapon arm. Grip is the desired hand position in model
// space relative to the body origin, at zero aim pitch.
type HoldArmSpec struct {
	Hip, Knee, End, Hand string
	Side                 float32
	Grip                 maths.Vec3
}
