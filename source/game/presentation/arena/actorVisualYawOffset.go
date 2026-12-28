package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// actorVisualYawOffset aligns each mesh's authored forward axis with the
// actor's gameplay forward (-Z at yaw 0). Character and enemy meshes are
// authored facing Blender -Y, which maps to engine +Z before this rotation.
func actorVisualYawOffset(kind session.ActorKind) float32 {
	switch kind {

	case session.KindKeen, session.KindYorp, session.KindGarg, session.KindVorticonGuard, session.KindVorticonGrunt, session.KindVorticonNinja, session.KindVorticonWoman, session.KindVorticonElder, session.KindRobot:
		return maths.Pi

	default:
		return 0

	}
}
