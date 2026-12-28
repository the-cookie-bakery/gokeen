package sessionadapter

import maths "gokeen/engine/mathematics"

func levelsVec(value maths.Vec3) [3]float32 {
	return [3]float32{float32(value.X), float32(value.Y), float32(value.Z)}
}
