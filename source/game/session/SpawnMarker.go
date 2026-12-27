package session

import maths "gokeen/engine/mathematics"

// SpawnMarker is a named location where a particular kind of actor can enter
// the match. Arena levels provide these as entities.
type SpawnMarker struct {
	Kind     ActorKind
	Position maths.Vec3
	Yaw      float32
	// Slot is 1..4 for explicit co-op spawn assignment; zero keeps list order.
	Slot int
}
