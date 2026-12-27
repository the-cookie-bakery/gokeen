package world

import "fmt"
import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"

// BuildStaticMesh combines level geometry and tile collision into one static
// triangle world.
func BuildStaticMesh(store *assets.Store, level *levels.Level) (*physics.Mesh, error) {
	if store == nil || level == nil {

		return nil, fmt.Errorf("WORLD: nil store or level")
	}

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
		if err != nil {

			return nil, fmt.Errorf("WORLD: geometry %q collision mesh %q: %w", geometry.ID, mesh_id, err)
		}

		transform := geometry.Transform.Transform().Matrix()
		positions := make([]maths.Vec3, len(mesh.Vertices))
		for i, vertex := range mesh.Vertices {

			positions[i] = transform.TransformPoint(vertex.Position)
		}

		triangles = append(triangles, physics.TrianglesFromIndexed(positions, mesh.Indices)...)
	}

	if tile_visual, tile_collision, has_tiles, err := levels.BuildTileMeshes(level, store.Pack()); err != nil {

		return nil, fmt.Errorf("WORLD: build tile geometry: %w", err)
	} else if has_tiles == true {

		_ = tile_visual
		positions := make([]maths.Vec3, len(tile_collision.Vertices))
		for i, vertex := range tile_collision.Vertices {

			positions[i] = vertex.Position
		}

		triangles = append(triangles, physics.TrianglesFromIndexed(positions, tile_collision.Indices)...)
	}

	if len(triangles) == 0 {

		return physics.NewMesh(nil), nil
	}

	return physics.NewMesh(triangles), nil
}
