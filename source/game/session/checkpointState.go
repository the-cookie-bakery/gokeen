package session

import maths "gokeen/engine/mathematics"

type checkpointState struct {
	ID        string
	Position  maths.Vec3
	Yaw       float32
	Health    int
	Magazine  int
	SaveState bool
}
