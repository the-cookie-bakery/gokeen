package levels

import "gokeen/assets"
import "fmt"

// ValidateMeshesOnGrid verifies that every vertex of every referenced level
// geometry mesh lies on the global level grid. This makes imported/converted
// meshes subject to the same grid rule as authored tiles and entities.
func ValidateMeshesOnGrid(level *Level, store *assets.Store) error {

	if (level == nil || store == nil) == false {

		seen := make(map[string]bool)
		for _, g := range level.Geometry {
			for _, meshID := range []string{g.Mesh, g.Collision} {

				if meshID == "" || seen[meshID] {
					continue
				}
				seen[meshID] = true
				mesh, err := store.Mesh(assets.MeshID(meshID))
				if err == nil {
					for i, v := range mesh.Vertices {
						if GridVecWorld(v.Position) == false {
							return fmt.Errorf("levels.ValidateMeshesOnGrid: Geometry %q mesh %q vertex %d at %v is off the %.2fm grid", g.ID, meshID, i, v.Position, GridSize)
						}
					}
				} else {
					return fmt.Errorf("levels.ValidateMeshesOnGrid: Geometry %q mesh %q: %w", g.ID, meshID, err)
				}

			}
		}
		return nil

	} else {
		return nil
	}

}
