package arena

import maths "gokeen/engine/mathematics"

type portalLinkDef struct {
	center     maths.Vec3
	srcYaw     float32
	exitCenter maths.Vec3
	dstYaw     float32
	w, h       float32
	tint       [4]float32
	exitOnly   bool
}
