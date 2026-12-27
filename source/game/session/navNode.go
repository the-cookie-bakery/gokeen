package session

import maths "gokeen/engine/mathematics"

type navNode struct {
	pos       maths.Vec3
	cellX     int
	cellZ     int
	neighbors []int
}
