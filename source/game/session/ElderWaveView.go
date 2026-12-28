package session

import maths "gokeen/engine/mathematics"

// ElderWaveView is the public snapshot view of one retaliatory projectile.
type ElderWaveView struct {
	Owner     ActorID
	Target    ActorID
	Position  maths.Vec3
	Direction maths.Vec3
	Life      float32
}
