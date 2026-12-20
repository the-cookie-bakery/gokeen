package session

import (
	"fmt"

	"gokeen/assets"
	"gokeen/engine/mathematics"
	"gokeen/engine/physics"
	"gokeen/levels"
)

// WorldFromLevel combines every geometry instance's collision (or visual
// fallback) mesh into a single static triangle-world, applying each instance's
// transform. The legacy runtime only used the first geometry instance; arena
// and future composed levels need all of them.
func WorldFromLevel(store *assets.Store, level *levels.Level) (*physics.Mesh, error) {
	if store == nil || level == nil {
		return nil, fmt.Errorf("nil store or level")
	}
	var triangles []physics.Triangle
	for _, g := range level.Geometry {
		meshID := g.Collision
		if meshID == "" {
			if g.Visible != nil && *g.Visible {
				continue
			}
			meshID = g.Mesh
		}
		if meshID == "" {
			continue
		}
		mesh, err := store.Mesh(assets.MeshID(meshID))
		if err != nil {
			return nil, fmt.Errorf("geometry %q collision mesh %q: %w", g.ID, meshID, err)
		}
		transform := g.Transform.Transform().Matrix()
		positions := make([]maths.Vec3, len(mesh.Vertices))
		for i, v := range mesh.Vertices {
			positions[i] = transform.TransformPoint(v.Position)
		}
		triangles = append(triangles, physics.TrianglesFromIndexed(positions, mesh.Indices)...)
	}
	if tileVisual, tileCollision, hasTiles, err := levels.BuildTileMeshes(level, store.Pack()); err != nil {
		return nil, fmt.Errorf("build tile geometry: %w", err)
	} else if hasTiles {
		_ = tileVisual
		positions := make([]maths.Vec3, len(tileCollision.Vertices))
		for i, v := range tileCollision.Vertices {
			positions[i] = v.Position
		}
		triangles = append(triangles, physics.TrianglesFromIndexed(positions, tileCollision.Indices)...)
	}
	if len(triangles) == 0 {
		return physics.NewMesh(nil), nil
	}
	return physics.NewMesh(triangles), nil
}
