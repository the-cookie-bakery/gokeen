package gameharness

import "gokeen/levels"

// PathStep is one movement action between adjacent path nodes.
type PathStep struct {
	Action string      `json:"action"`
	To     levels.Vec3 `json:"to"`
}
