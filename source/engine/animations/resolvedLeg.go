package animations

import maths "gokeen/engine/mathematics"

type resolvedLeg struct {
	spec           LegSpec
	hip, knee, end int
	foot           int
	l1, l2, reach  float32
	restFoot       maths.Vec3
	hipRest        maths.Vec3
}
