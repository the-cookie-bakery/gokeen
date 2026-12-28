package levels

import maths "gokeen/engine/mathematics"

// HazardTileVolumes returns the grid cells of lethal/hazard tiles. These tiles
// are visual-only in the static collision mesh and kill/respawn actors that
// overlap them.
func HazardTileVolumes(level *Level) []TileVolume {

	if level != nil {

		var out []TileVolume
		for _, tile := range level.Tiles {

			if IsHazard(tile.Kind) == false {
				continue
			}
			min := tile.Position.Vector()
			out = append(out, TileVolume{ID: tile.ID, Min: min, Max: min.Add(maths.V3(GridSize, GridSize, GridSize))})

		}
		return out

	} else {
		return nil
	}

}
