package components

import maths "gokeen/engine/mathematics"

// Pickup is a collectible pickup entity.
type Pickup struct {
	ID        string
	Item      string
	Amount    int
	Score     int
	Position  maths.Vec3
	Radius    float32
	Collected bool
}
