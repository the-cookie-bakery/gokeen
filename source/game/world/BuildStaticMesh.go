package world

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "fmt"

// BuildStaticMesh combines level geometry and tile collision into one static
// triangle world.
func BuildStaticMesh(store *assets.Store, level *levels.Level) (*physics.Mesh, error) {

	if (store == nil || level == nil) == false {

		var triangles []physics.Triangle
		for _, geometry := range level.Geometry {

			mesh_id := geometry.Collision
			if mesh_id == "" {

				if geometry.Visible != nil && *geometry.Visible == true {

					continue
				}

				mesh_id = geometry.Mesh

			}

			if mesh_id == "" {

				continue
			}

			mesh, err := store.Mesh(assets.MeshID(mesh_id))
			if err == nil {

				transform := geometry.Transform.Transform().Matrix()
				positions := make([]maths.Vec3, len(mesh.Vertices))
				for i, vertex := range mesh.Vertices {

					positions[i] = transform.TransformPoint(vertex.Position)
				}

				triangles = append(triangles, physics.TrianglesFromIndexed(positions, mesh.Indices)...)

			} else {
				return nil, fmt.Errorf("world.BuildStaticMesh: WORLD: geometry %q collision mesh %q: %w", geometry.ID, mesh_id, err)
			}

		}

		if tile_visual, tile_collision, has_tiles, err := levels.BuildTileMeshes(level, store.Pack()); err == nil {
			if has_tiles == true {

				_ = tile_visual
				positions := make([]maths.Vec3, len(tile_collision.Vertices))
				for i, vertex := range tile_collision.Vertices {

					positions[i] = vertex.Position
				}

				triangles = append(triangles, physics.TrianglesFromIndexed(positions, tile_collision.Indices)...)

			}
		} else {
			return nil, fmt.Errorf("world.BuildStaticMesh: WORLD: build tile geometry: %w", err)
		}

		if len(triangles) != 0 {
			return physics.NewMesh(triangles), nil
		} else {
			return physics.NewMesh(nil), nil
		}

	} else {
		return nil, fmt.Errorf("world.BuildStaticMesh: WORLD: nil store or level")
	}

}
