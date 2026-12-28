package gameharness

import "gokeen/levels"

// NearFilter limits discovery to a sphere around position.
type NearFilter struct {
	Position levels.Vec3 `json:"position"`
	Radius   float32     `json:"radius"`
}
