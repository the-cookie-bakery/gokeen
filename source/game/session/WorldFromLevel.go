package session

import "gokeen/assets"
import "gokeen/engine/physics"
import "gokeen/game/world"
import "gokeen/levels"

// WorldFromLevel combines every geometry instance's collision (or visual
// fallback) mesh and tile collision into a single static triangle world.
func WorldFromLevel(store *assets.Store, level *levels.Level) (*physics.Mesh, error) {
	return world.BuildStaticMesh(store, level)
}
