package levels

import maths "gokeen/engine/mathematics"

// TileLightSources returns world-space point-light sources for every light tile
// in the level. The light sits at the centre of its grid cell.
func TileLightSources(level *Level) []TileLightSource {

	if level != nil {

		half := GridSize * 0.5
		var out []TileLightSource
		for _, tile := range level.Tiles {

			if tile.Kind != TileLight || tile.Light == nil {
				continue
			}
			out = append(out, TileLightSource{
				ID:       tile.ID,
				Position: tile.Position.Vector().Add(maths.V3(half, half, half)),
				Light:    *tile.Light,
			})

		}
		return out

	} else {
		return nil
	}

}
