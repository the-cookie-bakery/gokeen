package components

import maths "gokeen/engine/mathematics"

// ElevatorWaypoint is one stop on an elevator route.
type ElevatorWaypoint struct {
	Position maths.Vec3
	Wait     float32
}
