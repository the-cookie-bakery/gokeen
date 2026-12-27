package session

import maths "gokeen/engine/mathematics"

// ElevatorView is the read-only state presentation/netplay needs for a moving
// platform. Point is the platform volume centre.
type ElevatorView struct {
	ID       string
	Point    maths.Vec3
	Size     maths.Vec3
	Velocity maths.Vec3
	State    uint8
}
