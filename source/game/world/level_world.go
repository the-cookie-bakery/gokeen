package world

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/levels"

// LevelWorld is the built runtime view of a level: ECS entities, physics
// space, stable authored IDs, and the script runtime.
type LevelWorld struct {
	ECS      *ecs.World
	Physics  *physics.World
	Builder  *scene.Builder
	Entities map[string]ecs.EntityID
	Scripts  *script.Engine
	Level    *levels.Level
}
