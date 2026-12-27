package script

import "gokeen/engine/ecs"

// Resolver maps stable source/entity IDs to live ECS handles.
type Resolver func(source_id string) (ecs.EntityID, bool)
