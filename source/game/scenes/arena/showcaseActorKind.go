package arena

import "gokeen/game/session"

// showcaseActorKind maps a showcase entity kind string to an actor kind.
func showcaseActorKind(kind string) (session.ActorKind, bool) {

	switch kind {

	case "keen":
		return session.KindKeen, true

	case "yorp":
		return session.KindYorp, true

	case "robot":
		return session.KindRobot, true

	case "garg":
		return session.KindGarg, true

	case "vorticon_guard":
		return session.KindVorticonGuard, true

	case "vorticon", "vorticon_grunt":
		return session.KindVorticonGrunt, true

	case "vorticon_ninja":
		return session.KindVorticonNinja, true

	case "vorticon_woman":
		return session.KindVorticonWoman, true

	case "vorticon_elder":
		return session.KindVorticonElder, true

	default:
		return 0, false

	}

}
