package gameharness

import "gokeen/levels"

type gridCell struct{ X, Y, Z int }

func gridCellFrom(position levels.Vec3) (gridCell, bool) {

	x, ok_x := cellOf(position[0])
	y, ok_y := cellOf(position[1])
	z, ok_z := cellOf(position[2])
	return gridCell{x, y, z}, ok_x && ok_y && ok_z

}
