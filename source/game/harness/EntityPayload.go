package gameharness

import "gokeen/levels"

// EntityPayload describes a decorative, non-simulating showcase entity. Active
// actors, doors, elevators, switches, spawn markers, and scripted objects are
// deliberately not part of this allowlist.
type EntityPayload struct {
	Type     string       `json:"type"`
	Position levels.Vec3  `json:"position"`
	Rotation levels.Euler `json:"rotation,omitempty"`
	Kind     string       `json:"kind,omitempty"`
	State    string       `json:"state,omitempty"`
}
