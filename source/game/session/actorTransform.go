package session

import maths "gokeen/engine/mathematics"

// actorTransform converts an actor's feet position and yaw into a transform.
func actorTransform(actor *Actor) maths.Transform {
	return maths.Transform{
		Position: actor.Position,
		Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), -actor.Yaw),
		Scale:    maths.V3(1, 1, 1),
	}
}
