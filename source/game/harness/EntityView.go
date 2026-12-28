package gameharness

import "gokeen/levels"

// EntityView is the public representation returned by discovery.
type EntityView struct {
	Handle    string       `json:"handle"`
	ID        string       `json:"id"`
	Source    string       `json:"source"`
	Kinds     []string     `json:"kinds"`
	Type      string       `json:"type"`
	Variant   string       `json:"variant,omitempty"`
	Position  levels.Vec3  `json:"position"`
	Rotation  levels.Euler `json:"rotation,omitempty"`
	Protected bool         `json:"protected"`
	Owned     bool         `json:"owned"`
	Owner     string       `json:"owner,omitempty"`
	Style     string       `json:"style,omitempty"`
}
