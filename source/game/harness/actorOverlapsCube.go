package gameharness

import "gokeen/levels"

func actorOverlapsCube(actors []ActorView, position levels.Vec3) bool {

	cell, _ := gridCellFrom(position)
	min_x, max_x := float32(cell.X), float32(cell.X+1)
	min_y, max_y := float32(cell.Y), float32(cell.Y+1)
	min_z, max_z := float32(cell.Z), float32(cell.Z+1)
	for _, actor := range actors {

		radius := actor.Radius
		if radius <= 0 {
			radius = 0.3
		}
		height := actor.Height
		if height <= 0 {
			height = 1.6
		}
		pos := actor.Position
		if pos[0]+radius <= min_x || pos[0]-radius >= max_x || pos[2]+radius <= min_z || pos[2]-radius >= max_z {
			continue
		}
		if pos[1]+height <= min_y || pos[1] >= max_y {
			continue
		}
		return true

	}
	return false

}
