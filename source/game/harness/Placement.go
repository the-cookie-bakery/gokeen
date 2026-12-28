package gameharness

import "gokeen/levels"

// Placement is a proposed tile addition. It is not applied by find_path.
type Placement struct {
	Kind     string       `json:"kind"`
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
}
