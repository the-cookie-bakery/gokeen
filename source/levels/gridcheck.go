package levels

import (
	"fmt"

	"gokeen/assets"
)

// ValidateMeshesOnGrid verifies that every vertex of every referenced level
// geometry mesh lies on the global level grid. This makes imported/converted
// meshes subject to the same grid rule as authored tiles and entities.
func ValidateMeshesOnGrid(level *Level, store *assets.Store) error {
	if level == nil || store == nil {
		return nil
	}
	seen := make(map[string]bool)
	for _, g := range level.Geometry {
		for _, meshID := range []string{g.Mesh, g.Collision} {
			if meshID == "" || seen[meshID] {
				continue
			}
			seen[meshID] = true
			mesh, err := store.Mesh(assets.MeshID(meshID))
			if err != nil {
				return fmt.Errorf("geometry %q mesh %q: %w", g.ID, meshID, err)
			}
			for i, v := range mesh.Vertices {
				if !GridVecWorld(v.Position) {
					return fmt.Errorf("geometry %q mesh %q vertex %d at %v is off the %.2fm grid", g.ID, meshID, i, v.Position, GridSize)
				}
			}
		}
	}
	return nil
}
