package script

import "gokeen/engine/camera"
import "gokeen/engine/ecs"

// Context is the sandboxed interface exposed to script actions and
// conditions. Implementations expose only commands and queries, never raw
// gameplay state mutation.
type Context interface {
	World() *ecs.World

	Queue() *ecs.CommandQueue

	Resolve(source_id string) (ecs.EntityID, bool)

	Emit(event string, data Args)

	RequestCamera(request camera.Request)

	Spawn(request SpawnRequest) (ecs.EntityID, error)

	Time() float32
}
