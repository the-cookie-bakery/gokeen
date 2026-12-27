package animations

import maths "gokeen/engine/mathematics"

type eyeSpring struct {
	bone          int
	gazeBone      int
	gazeOrigin    maths.Vec3
	angle, vel    float32
	roll, rollVel float32
	factor        float32
}
