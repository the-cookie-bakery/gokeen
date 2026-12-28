package session

func vorticonDisplayName(kind ActorKind) string {
	switch kind {

	case KindVorticonGuard:
		return "Vorticon Guard"

	case KindVorticonGrunt:
		return "Vorticon Grunt"

	case KindVorticonNinja:
		return "Vorticon Ninja"

	case KindVorticonWoman:
		return "Vorticon Mother"

	case KindVorticonElder:
		return "Vorticon Elder"

	default:
		return "Vorticon"

	}
}
