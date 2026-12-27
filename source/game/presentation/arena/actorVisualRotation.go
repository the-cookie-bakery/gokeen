package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// actorVisualRotation returns the model-space to world-space rotation for an
// actor visual.
func actorVisualRotation(a *session.Actor) maths.Quat {
	return maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw+actorVisualYawOffset(a.Kind))
}
