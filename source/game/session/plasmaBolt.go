package session

import maths "gokeen/engine/mathematics"

type plasmaBolt struct {
	owner     ActorID
	pos, dir  maths.Vec3
	remaining float32
}
