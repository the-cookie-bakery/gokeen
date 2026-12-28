package session

import maths "gokeen/engine/mathematics"

// ElderConjurer is implemented by a host-side bridge that submits an ordinary
// harness spawn_item transaction. Returning true means the transaction landed
// and the effective level now contains the pickup.
type ElderConjurer interface {
	ConjureElderItem(owner ActorID, item string, position maths.Vec3) bool
}
