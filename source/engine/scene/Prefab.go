package scene

import "gokeen/engine/ecs"

// Prefab creates one or more entities from a placement.
type Prefab interface {
	Type() string

	Spawn(spawner Spawner, placement Placement) ([]ecs.EntityID, error)
}
