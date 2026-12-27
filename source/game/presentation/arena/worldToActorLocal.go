package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// worldToActorLocal rotates a world direction into the actor's visual model
// frame.
func worldToActorLocal(a *session.Actor, dir maths.Vec3) maths.Vec3 {
	return maths.QFromAxisAngle(maths.V3(0, 1, 0), a.Yaw-actorVisualYawOffset(a.Kind)).Rotate(dir)
}
