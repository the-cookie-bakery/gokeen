package testdriver

import "gokeen/levels"

func pointerVec(value [3]int) *levels.Vec3 {

	converted := levelsVec(value)
	return &converted

}
