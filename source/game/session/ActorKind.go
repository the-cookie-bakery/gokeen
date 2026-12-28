package session

type ActorKind uint8

func (k ActorKind) String() string {
	switch k {

	case KindKeen:
		return "keen"

	case KindYorp:
		return "yorp"

	case KindRobot:
		return "robot"

	case KindGarg:
		return "garg"

	case KindVorticonGuard:
		return "vorticon_guard"

	case KindVorticonGrunt:
		return "vorticon_grunt"

	case KindVorticonNinja:
		return "vorticon_ninja"

	case KindVorticonWoman:
		return "vorticon_woman"

	default:
		return "unknown"

	}
}

func (k ActorKind) IsVorticon() bool {
	return k >= KindVorticonGuard && k <= KindVorticonWoman
}
