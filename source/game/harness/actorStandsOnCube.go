package gameharness

import "gokeen/levels"

func actorStandsOnCube(actors []ActorView, position levels.Vec3) bool {

	cell, _ := gridCellFrom(position)
	top := float32(cell.Y + 1)
	for _, actor := range actors {

		radius := actor.Radius
		if radius <= 0 {
			radius = 0.3
		}
		pos := actor.Position
		if pos[1] < top-0.12 || pos[1] > top+0.12 {
			continue
		}
		if pos[0]+radius <= float32(cell.X) || pos[0]-radius >= float32(cell.X+1) {
			continue
		}
		if pos[2]+radius <= float32(cell.Z) || pos[2]-radius >= float32(cell.Z+1) {
			continue
		}
		return true

	}
	return false

}
