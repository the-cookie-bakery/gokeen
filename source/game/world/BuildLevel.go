package world

import "gokeen/assets"
import "gokeen/engine/physics"
import "gokeen/levels"
import "fmt"

// BuildLevel creates the ECS/physics/script representation of a validated
// level. Every geometry instance, tile, and gameplay entity becomes a
// predefined entity in the world.
func BuildLevel(store *assets.Store, level *levels.Level) (*LevelWorld, error) {

	if (store == nil || level == nil) == false {

		static_mesh, err := BuildStaticMesh(store, level)
		if err == nil {
			return BuildEntities(level, physics.NewWorld(static_mesh))
		} else {
			return nil, err
		}

	} else {
		return nil, fmt.Errorf("world.BuildLevel: WORLD: nil store or level")
	}

}
