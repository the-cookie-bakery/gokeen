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

	case KindVorticonElder:
		return "vorticon_elder"

	default:
		return "unknown"

	}
}

// IsVorticon reports whether kind is one of the four hostile Vorticon bot
// kinds. The neutral Elder is deliberately excluded.
func (k ActorKind) IsVorticon() bool {

	switch k {

	case KindVorticonGuard, KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman:
		return true
	}
	return false

}
