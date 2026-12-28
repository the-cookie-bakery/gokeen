package gameharness

import "gokeen/levels"

// FindPathArgs requests a route. Target is a stable entity handle; To is used
// when Target is empty. Mode is "existing" or "build".
type FindPathArgs struct {
	From          levels.Vec3  `json:"from"`
	To            *levels.Vec3 `json:"to,omitempty"`
	Target        string       `json:"target,omitempty"`
	Mode          string       `json:"mode,omitempty"`
	MaxPlacements int          `json:"max_placements,omitempty"`
}
