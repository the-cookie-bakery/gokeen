package levels

import maths "gokeen/engine/mathematics"
import "math"

// TileNeighbors indexes authored cells without baking the chosen joins into
// the saved document. Light overlays never hide the underlying structure.
type TileNeighbors map[Vec3]string

// Only exact, closed cubes occlude a whole face. Leave partial shapes and
// bevelled neighbors visible even when their collision fills the cell.
func (cells TileNeighbors) hides(pos Vec3, normal maths.Vec3) bool {

	pos[0] += float32(math.Round(float64(normal.X)))
	pos[1] += float32(math.Round(float64(normal.Y)))
	pos[2] += float32(math.Round(float64(normal.Z)))
	name := cells[pos]
	return name == "mars_rock" || name == "mars_rock_top" || name == "ice_solid"

}

func (cells TileNeighbors) Resolve(tile TileSpec) TileSpec {

	at := func(x, y, z float32) string {
		return cells[Vec3{tile.Position[0] + x, tile.Position[1] + y, tile.Position[2] + z}]
	}
	switch tile.Variant {

	case "auto_column":
		below := at(0, -1, 0) == tile.Variant
		above := at(0, 1, 0) == tile.Variant
		switch {

		case above && below:
			tile.Variant = "column_shaft"

		case above:
			tile.Variant = "column_base"

		case below:
			tile.Variant = "column_cap"

		default:
			tile.Variant = "column_short"

		}

	case "auto_bridge":
		x, z := float32(1), float32(0)
		if int(tile.Rotation[1])%180 != 0 {
			x, z = 0, 1
		}
		if at(x, 0, z) == tile.Variant && at(-x, 0, -z) == tile.Variant {
			tile.Variant = "bridge_red"
		} else {
			tile.Variant = "bridge_anchor"
		}

	case "auto_mars", "auto_ice":
		fill, top, edge, corner := "mars_rock", "mars_rock_top", "mars_rock_edge", "mars_rock_corner"
		if tile.Variant == "auto_ice" {
			fill, top, edge, corner = "ice_solid", "ice_solid", "ice_edge", "ice_corner"
		}
		joined := func(x, y, z float32) bool {

			name := at(x, y, z)
			return name == tile.Variant || name == fill || name == top || name == edge || name == corner

		}
		// The zero-yaw lip faces +Z. The corner's second exposed face is -X.
		var open int
		for i, d := range [4][2]float32{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
			if joined(d[0], 0, d[1]) == false {
				open |= 1 << i
			}
		}
		tile.Rotation = Euler{}
		if joined(0, 1, 0) == true {
			tile.Variant = fill
		} else {

			tile.Variant = top
			for i, diagonal := range [4][2]float32{{-1, 1}, {1, 1}, {1, -1}, {-1, -1}} {

				front, left := 1<<i, 1<<((i+3)%4)
				if open == front {
					tile.Variant = edge
				} else if open == front|left {
					tile.Variant = corner
				} else if open == 0 && fill == "mars_rock" && joined(diagonal[0], 0, diagonal[1]) == false {
					tile.Variant = "mars_rock_inner_corner"
				} else {
					continue
				}
				tile.Rotation[1] = float32(i * 90)
				break

			}

		}

	}
	return tile

}
