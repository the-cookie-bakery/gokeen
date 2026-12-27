package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

// stepActorMovement is the shared movement kernel used by the authoritative
// session and the client-side local predictor. wish is already expressed as a
// world-space horizontal direction with length <= 1.
func stepActorMovement(world physics.Space, a *Actor, wish maths.Vec3, is_jump, is_charging bool, dt float32) bool {
	return stepActorMovementMode(world, a, wish, is_jump, is_charging, dt, 0, false)
}
