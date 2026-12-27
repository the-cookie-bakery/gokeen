package scene

import "gokeen/engine/ecs"
import "gokeen/engine/physics"

// Spawner is the engine context handed to prefabs while building a world.
type Spawner interface {
	World() *ecs.World

	Physics() *physics.World

	Queue() *ecs.CommandQueue

	BindID(source_id string, entity_id ecs.EntityID)

	ResolveID(source_id string) (ecs.EntityID, bool)
}
