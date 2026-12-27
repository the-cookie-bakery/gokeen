package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"
import "sort"

// buildNavGrid samples the static collision mesh on a 1 m grid, keeps
// walkable surfaces that have enough capsule clearance for the profile, and
// links nearby cells whose height differs by at most a ramp-sized step. It
// naturally handles stacked surfaces such as the floor under the central
// tunnel and the tunnel roof above it.
func buildNavGrid(world *physics.Mesh, profile Profile) *navGrid {

	if (world == nil || len(world.Triangles) == 0) == false {

		bounds := maths.EmptyAABB()
		for _, tri := range world.Triangles {
			bounds = bounds.ExpandByAABB(tri.Bounds())
		}
		if bounds.IsValid() == true {

			g := &navGrid{profile: profile, cells: make(map[cellKey][]int)}
			min_x, max_x := bounds.Min.X, bounds.Max.X
			min_z, max_z := bounds.Min.Z, bounds.Max.Z
			cols := int(math.Ceil(float64((max_x - min_x) / navCellSize)))
			rows := int(math.Ceil(float64((max_z - min_z) / navCellSize)))
			if (cols <= 0 || rows <= 0) == false {

				y_start := navMaxWalkY + 2
				y_min := bounds.Min.Y - 0.1
				for cz := 0; cz < rows; cz++ {

					z := min_z + (float32(cz)+0.5)*navCellSize
					for cx := 0; cx < cols; cx++ {

						x := min_x + (float32(cx)+0.5)*navCellSize
						for _, y := range walkableSurfaces(world, x, z, y_min, y_start) {

							pos := maths.V3(x, y+0.05, z)
							clearance_pos := pos.Add(maths.V3(0, navClearanceLift, 0))
							capsule := profileCapsule(profile, clearance_pos)
							if len(world.CapsuleContacts(capsule)) > 0 {
								continue
							}
							idx := len(g.nodes)
							g.nodes = append(g.nodes, navNode{pos: pos, cellX: cx, cellZ: cz})
							key := cellKey{cx, cz}
							g.cells[key] = append(g.cells[key], idx)

						}

					}

				}
				for i := range g.nodes {

					n := &g.nodes[i]
					for dx := -1; dx <= 1; dx++ {
						for dz := -1; dz <= 1; dz++ {

							if dx == 0 && dz == 0 {
								continue
							}
							key := cellKey{n.cellX + dx, n.cellZ + dz}
							for _, j := range g.cells[key] {

								other := &g.nodes[j]
								if i == j || absf(other.pos.Y-n.pos.Y) > navMaxStep {
									continue
								}
								if dx != 0 && dz != 0 {
									// Do not cut diagonally across the corner of a wall.
									if g.hasNodeNear(cellKey{n.cellX + dx, n.cellZ}, n.pos.Y) == false ||
										g.hasNodeNear(cellKey{n.cellX, n.cellZ + dz}, other.pos.Y) == false {
										continue
									}
								}
								if containsInt(n.neighbors, j) == false {
									n.neighbors = append(n.neighbors, j)
								}

							}

						}
					}
					sort.Slice(n.neighbors, func(a, b int) bool { return n.neighbors[a] < n.neighbors[b] })

				}
				return g

			} else {
				return nil
			}

		} else {
			return nil
		}

	} else {
		return nil
	}

}
