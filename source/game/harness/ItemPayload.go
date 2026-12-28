package gameharness

import "gokeen/levels"

// ItemPayload describes one conjured pickup at the bottom center of its cell.
type ItemPayload struct {
	Item     string      `json:"item"`
	Position levels.Vec3 `json:"position"`
}
