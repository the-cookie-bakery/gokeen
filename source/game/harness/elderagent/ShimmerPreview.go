package elderagent

import maths "gokeen/engine/mathematics"

// ShimmerPreview describes the world-space bounds a pending creation will
// occupy. The host renders these bounds with the portal-style shimmer material
// for the commit delay before the physical objects appear.
type ShimmerPreview struct {
	Center maths.Vec3
	Size   maths.Vec3
	Yaw    float32
}
