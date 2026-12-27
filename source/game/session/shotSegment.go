package session

import maths "gokeen/engine/mathematics"

type shotSegment struct {
	origin   maths.Vec3
	dir      maths.Vec3
	point    maths.Vec3
	normal   maths.Vec3
	target   ActorID
	headshot bool
	hitWorld bool
}
