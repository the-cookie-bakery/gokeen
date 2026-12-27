package arena

import "gokeen/game/session"

// actorForwardSign returns +1 when the mesh front is -Z and -1 when it is +Z.
func actorForwardSign(kind session.ActorKind) float32 {

	if actorVisualYawOffset(kind) == 0 {
		return 1
	} else {
		return -1
	}

}
