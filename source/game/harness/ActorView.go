package gameharness

import "gokeen/levels"

// ActorView is a live actor capsule used for occupancy and trapping checks.
type ActorView struct {
	ID       string      `json:"id"`
	Position levels.Vec3 `json:"position"`
	Radius   float32     `json:"radius"`
	Height   float32     `json:"height,omitempty"`
}
