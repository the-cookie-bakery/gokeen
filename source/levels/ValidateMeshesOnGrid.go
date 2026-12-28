package levels

import "gokeen/assets"
import "fmt"

// ValidateMeshesOnGrid verifies that every vertex of every referenced level
// collision mesh lies on the global level grid. Like BuildStaticMesh, skip
// explicitly visual-only props; Level.Validate still checks their transforms.
func ValidateMeshesOnGrid(level *Level, store *assets.Store) error {

	if (level == nil || store == nil) == false {

		seen := make(map[string]bool)
		for _, g := range level.Geometry {

			if g.Visible != nil && *g.Visible == true && g.Collision == "" {
				continue
			}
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
