package components

import "gokeen/engine/ecs"

// Parent links an entity to another entity in a script-defined hierarchy.
type Parent struct {
	Entity ecs.EntityID
}
