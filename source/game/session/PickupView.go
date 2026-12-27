package session

import maths "gokeen/engine/mathematics"

// PickupView is read-only pickup state used by presentation and clients.
type PickupView struct {
	ID        string
	Item      string
	Card      string
	Position  maths.Vec3
	Collected bool
}
