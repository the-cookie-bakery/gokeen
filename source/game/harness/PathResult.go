package gameharness

import "gokeen/levels"

// PathResult reports a route and, in build mode, the placements required.
type PathResult struct {
	Found      bool        `json:"found"`
	From       levels.Vec3 `json:"from"`
	To         levels.Vec3 `json:"to"`
	Mode       string      `json:"mode"`
	Steps      []PathStep  `json:"steps,omitempty"`
	Placements []Placement `json:"placements,omitempty"`
	Note       string      `json:"note,omitempty"`
}
