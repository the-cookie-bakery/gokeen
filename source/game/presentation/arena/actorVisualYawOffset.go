package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// actorVisualYawOffset aligns each mesh's authored forward axis with the
// actor's gameplay forward (-Z at yaw 0). Keen is authored facing -Z; the
// legacy Yorp and Garg meshes are authored facing +Z.
func actorVisualYawOffset(kind session.ActorKind) float32 {
	switch kind {

	case session.KindYorp, session.KindGarg, session.KindVorticon:
		return maths.Pi

	default:
		return 0

	}
}
