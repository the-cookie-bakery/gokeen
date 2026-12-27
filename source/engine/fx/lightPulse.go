package fx

import maths "gokeen/engine/mathematics"

type lightPulse struct {
	pos       maths.Vec3
	color     [3]float32
	radius    float32
	intensity float32
	life      float32
	maxLife   float32
}
