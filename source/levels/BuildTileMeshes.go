package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "fmt"
import "sort"

// BuildTileMeshes compiles the level's grid tiles into world-space visual and
// collision meshes without needing a pre-baked pack asset. Transparent light
// tiles generate no geometry; visible light tiles generate visual-only emissive
// cubes and never contribute collision.
func BuildTileMeshes(level *Level, pack *assets.Pack) (visual assets.Mesh, collision assets.Mesh, hasTiles bool, err error) {

	if level == nil || len(level.Tiles) == 0 {
		return assets.Mesh{}, assets.Mesh{}, false, nil
	} else if pack == nil {
		return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Tile meshes require an asset pack")
	} else {

		vis_by_mat := make(map[assets.MaterialID]*tileGeo)
		col_geo := &tileGeo{}
		for _, tile := range level.Tiles {

			min := tile.Position.Vector()
			max := min.Add(maths.V3(GridSize, GridSize, GridSize))
			if tile.Kind == TileLight {

				if tile.Light == nil || tile.Light.Visible == false {
					continue
				}
				mat, ok := pack.LightMaterial(level.Style, tile.Light.Type, true)
				if ok == true {

					g := vis_by_mat[mat]
					if g == nil {

						g = &tileGeo{}
						vis_by_mat[mat] = g

					}
					addTileBox(g, mat, min, max)
					continue

				} else {
					return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Style %q has no visible material for %s light tiles", level.Style, tile.Light.Type)
				}

			}
			mat, ok := pack.TileMaterial(level.Style, tile.Kind)
			if ok == true {

				if IsHazard(tile.Kind) && tile.Kind != TileHazard {

					mesh, found := pack.Meshes[assets.MeshID(level.Style+"/mesh/block/"+tile.Kind)]
					if found == false {
						return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Missing hazard block %s/%s", level.Style, tile.Kind)
					}
					addHazardMesh(vis_by_mat, mesh, tile)
					continue

				}

				g := vis_by_mat[mat]
				if g == nil {

					g = &tileGeo{}
					vis_by_mat[mat] = g

				}
				switch tile.Kind {

				case TileRamp:
					high := tileRampHigh(tile.Rotation[1])
					addTileRamp(g, mat, min, max, high)
					addTileRamp(col_geo, mat, min, max, high)

				case TileHazard:
					// Hazards are visible volumes but are handled as lethal tile triggers
					// by the session runtime rather than static collision.
					addTileBox(g, mat, min, max)

				case TilePlatform:
					// Thin platform: solid slab occupying the top quarter of the cell.
					slab_min := maths.V3(min.X, max.Y-GridSize*0.25, min.Z)
					addTileBox(g, mat, slab_min, max)
					addTileBox(col_geo, mat, slab_min, max)

				case TilePole:
					// Climbable poles render as a narrow vertical shaft and never block
					// movement.
					inset := GridSize * 0.375
					pole_min := maths.V3(min.X+inset, min.Y, min.Z+inset)
					pole_max := maths.V3(max.X-inset, max.Y, max.Z-inset)
					addTileBox(g, mat, pole_min, pole_max)

				default:
					addTileBox(g, mat, min, max)
					addTileBox(col_geo, mat, min, max)

				}

			} else {
				return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Style %q has no material for %q tiles", level.Style, tile.Kind)
			}

		}
		mats := make([]assets.MaterialID, 0, len(vis_by_mat))
		for mat := range vis_by_mat {
			mats = append(mats, mat)
		}
		sort.Slice(mats, func(i, j int) bool { return mats[i] < mats[j] })
		visual = assets.Mesh{ID: TileVisualMeshID, Name: "level tiles visual"}
		for _, mat := range mats {

			g := vis_by_mat[mat]
			if g == nil || len(g.indices) == 0 {
				continue
			}
			base := uint32(len(visual.Vertices))
			visual.Vertices = append(visual.Vertices, g.verts...)
			start := uint32(len(visual.Indices))
			for _, idx := range g.indices {
				visual.Indices = append(visual.Indices, idx+base)
			}
			visual.Submeshes = append(visual.Submeshes, assets.Submesh{
				Material: mat, IndexStart: start, IndexCount: uint32(len(g.indices)),
			})

		}
		if (len(visual.Vertices) == 0 || len(visual.Indices) == 0) == false {

			visual.Bounds = tileBounds(visual.Vertices)
			collision = assets.Mesh{ID: TileCollisionMeshID, Name: "level tiles collision"}
			collision.Vertices = append(collision.Vertices, col_geo.verts...)
			collision.Indices = append(collision.Indices, col_geo.indices...)
			if len(collision.Vertices) > 0 {
				collision.Bounds = tileBounds(collision.Vertices)
			}
			return visual, collision, true, nil

		} else {
			return assets.Mesh{}, assets.Mesh{}, false, nil
		}

	}

}
