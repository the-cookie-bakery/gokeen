package scene

import "gokeen/engine/ecs"

// Linker is an optional prefab capability called after all placements have
// been spawned so cross-entity references can be resolved.
type Linker interface {
	Link(spawner Spawner, entities []ecs.EntityID) error
}
