package gameharness

import "gokeen/levels"

func protectedFootprints(level *levels.Level) map[gridCell]bool {

	protected := make(map[gridCell]bool)
	for _, tile := range level.Tiles {
		if cell, ok := gridCellFrom(tile.Position); ok == true {
			// The occupied cell itself is immutable. Empty space above a floor
			// remains available for added walls and props.
			protected[cell] = true
		}
	}
	for _, entity := range level.Entities {

		cell, ok := gridCellFrom(entity.Transform.Position)
		if ok == false {
			continue
		}
		radius := 1
		switch entity.Type {

		case "key_door", "transport_door", "sublevel_door", "exit", "level_exit", "elevator", "switch":
			radius = 2
		}
		for dx := -radius; dx <= radius; dx++ {
			for dz := -radius; dz <= radius; dz++ {
				for dy := -1; dy <= 3; dy++ {
					protected[gridCell{cell.X + dx, cell.Y + dy, cell.Z + dz}] = true
				}
			}
		}

	}
	return protected

}
