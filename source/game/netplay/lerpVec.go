package netplay

import maths "gokeen/engine/mathematics"

func lerpVec(a, b maths.Vec3, t float32) maths.Vec3 {
	return a.Add(b.Sub(a).Scale(t))
}
