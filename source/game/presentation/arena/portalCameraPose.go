package arena

import maths "gokeen/engine/mathematics"

type portalCameraPose struct {
	eye, aim, up, right maths.Vec3
	vp                  maths.Mat4
	near                float32
	clipPlane           [4]float32
}
