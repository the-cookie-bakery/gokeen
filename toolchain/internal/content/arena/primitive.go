package arena

import maths "gokeen/engine/mathematics"

type primitive struct {
	kind       string
	slot       Slot
	min        maths.Vec3
	max        maths.Vec3
	high       HighSide
	visualOnly bool
}
