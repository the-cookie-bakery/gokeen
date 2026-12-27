package session

import maths "gokeen/engine/mathematics"

// Event describes something that happened during a tick. Clients use these for
// feedback (tracers, hit markers, kill feed) and future networking.
type Event struct {
	Tick      uint64
	Type      EventType
	Name      string
	Actor     ActorID
	Target    ActorID
	Slot      int
	Team      Team
	Amount    int
	Headshot  bool
	Score     int
	Origin    maths.Vec3
	Direction maths.Vec3
	Point     maths.Vec3
	Normal    maths.Vec3
}
