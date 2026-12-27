package session

// randomVorticonKind picks uniformly from the four Vorticon variants using the
// session's deterministic RNG.
func (s *Session) randomVorticonKind() ActorKind {
	if s == nil || s.rng == nil {
		return KindVorticonGuard
	}
	return ActorKind(KindVorticonGuard + ActorKind(s.rng.Intn(4)))
}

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
	default:
		return "Vorticon"
	}
}
