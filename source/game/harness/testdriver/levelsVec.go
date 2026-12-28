package testdriver

import "gokeen/levels"

func levelsVec(value [3]int) levels.Vec3 {
	return levels.Vec3{float32(value[0]), float32(value[1]), float32(value[2])}
}
