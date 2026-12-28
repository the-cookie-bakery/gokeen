package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

type pendingElderConjure struct {
	owner    session.ActorID
	item     string
	position maths.Vec3
	readyAt  float32
}
