package session

import maths "gokeen/engine/mathematics"

func heuristic(a, b maths.Vec3) float32 {
	return a.Distance(b)
}
