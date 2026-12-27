package levels

import maths "gokeen/engine/mathematics"

// PoleTileVolumes returns the grid cells occupied by climbable poles.
func PoleTileVolumes(level *Level) []TileVolume {

	if level != nil {

		var out []TileVolume
		for _, tile := range level.Tiles {

			if tile.Kind != TilePole {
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
