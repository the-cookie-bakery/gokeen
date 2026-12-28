package levels

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "fmt"
import "sort"

func compileTileMeshes(level *Level, pack *assets.Pack, should_render bool) (visual assets.Mesh, collision assets.Mesh, hasTiles bool, err error) {

	if level == nil || len(level.Tiles) == 0 {
		return assets.Mesh{}, assets.Mesh{}, false, nil
	} else if pack == nil {
		return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Tile meshes require an asset pack")
	} else {

		vis_by_mat := make(map[assets.MaterialID]*tileGeo)
		col_geo := &tileGeo{
			verts:   make([]assets.Vertex, 0, len(level.Tiles)*24),
			indices: make([]uint32, 0, len(level.Tiles)*36),
		}
		neighbors := IndexTileNeighbors(level.Tiles)
		for _, tile := range level.Tiles {

			min := tile.Position.Vector()
			max := min.Add(maths.V3(GridSize, GridSize, GridSize))
			if tile.Variant != "" {

				style := pack.Styles[assets.StyleID(level.Style)]
				tile = neighbors.Resolve(tile)
				id, err := TileVariantMesh(style, tile)
				mesh, found := pack.Meshes[id]
				if err == nil && found {

					if tile.Kind == TileRamp {
						// Ramp yaw advances from -Z to +X, opposite quaternion yaw.
						tile.Rotation[1] = -tile.Rotation[1]
					}
					if should_render == true {
						addPackedTileMesh(vis_by_mat, mesh, tile, neighbors)
					}
					switch tile.Kind {

					case TileHazard:
						continue

					case TileRamp:
						addTileRamp(col_geo, "", min, max, tileRampHigh(-tile.Rotation[1]))
						continue

					case TilePlatform:
						min.Y = max.Y - GridSize*0.25

					case TileCover:
						// Narrow architectural details use their rotated bounds.
						center := min.Add(maths.V3(.5, 0, .5))
						q := tile.Rotation.Quaternion()
						a := center.Add(q.Rotate(mesh.Bounds.Min))
						b := center.Add(q.Rotate(mesh.Bounds.Max))
						min, max = a.Min(b), a.Max(b)

					}
					addTileBox(col_geo, "", min, max)
					continue

				} else if err != nil {
					return assets.Mesh{}, assets.Mesh{}, false, err
				} else {
					return assets.Mesh{}, assets.Mesh{}, false, fmt.Errorf("levels.BuildTileMeshes: Missing variant mesh %q", id)
				}

			}
			if tile.Kind == TileLight {

				if should_render == false || tile.Light == nil || tile.Light.Visible == false {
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
					if should_render == true {
						addPackedTileMesh(vis_by_mat, mesh, tile, neighbors)
					}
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
		if should_render == false {

			collision = assets.Mesh{ID: TileCollisionMeshID, Vertices: col_geo.verts, Indices: col_geo.indices}
			if len(collision.Vertices) > 0 {
				collision.Bounds = tileBounds(collision.Vertices)
			}
			return visual, collision, true, nil

		}
		mats := make([]assets.MaterialID, 0, len(vis_by_mat))
		vertex_count, index_count := 0, 0
		for mat, group := range vis_by_mat {

			mats = append(mats, mat)
			vertex_count += len(group.verts)
			index_count += len(group.indices)

		}
		sort.Slice(mats, func(i, j int) bool { return mats[i] < mats[j] })
		visual = assets.Mesh{
			ID: TileVisualMeshID, Name: "level tiles visual",
			Vertices:  make([]assets.Vertex, 0, vertex_count),
			Indices:   make([]uint32, 0, index_count),
			Submeshes: make([]assets.Submesh, 0, len(mats)),
		}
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
			collision.Vertices = col_geo.verts
			collision.Indices = col_geo.indices
			if len(collision.Vertices) > 0 {
				collision.Bounds = tileBounds(collision.Vertices)
			}
			return visual, collision, true, nil

		} else {
			return assets.Mesh{}, assets.Mesh{}, false, nil
		}

	}

}
