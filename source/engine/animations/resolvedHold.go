package animations

import maths "gokeen/engine/mathematics"

type resolvedHold struct {
	hip, knee, end, hand int
	l1, l2, handLen      float32
	side                 float32
	grip                 maths.Vec3
}
