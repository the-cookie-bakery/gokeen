package arena

import "gokeen/game/session"

func defaultShowcaseState(kind session.ActorKind) string {

	switch kind {

	case session.KindKeen:
		return "idle"

	case session.KindYorp, session.KindGarg:
		return "think"

	case session.KindVorticonGuard, session.KindVorticonGrunt, session.KindVorticonNinja, session.KindVorticonWoman, session.KindVorticonElder, session.KindRobot:
		return "idle"

	default:
		return ""

	}

}
