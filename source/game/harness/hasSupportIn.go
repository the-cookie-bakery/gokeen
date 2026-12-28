package gameharness

import "gokeen/levels"

func hasSupportIn(level *levels.Level, position levels.Vec3) bool {

	cell, ok := gridCellFrom(position)
	if ok == true {

		target := gridCell{cell.X, cell.Y - 1, cell.Z}
		for _, tile := range level.Tiles {

			existing, valid := gridCellFrom(tile.Position)
			if valid && existing == target && solidKind(tile.Kind) {
				return true
			}

		}
		return false

	} else {
		return false
	}

}
