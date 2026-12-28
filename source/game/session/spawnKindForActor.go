package session

// spawnKindForActor maps actor kinds to prefab spawn kind strings.
func spawnKindForActor(kind ActorKind) string {
	switch kind {

	case KindKeen:
		return "keen_spawn"

	case KindYorp:
		return "yorp_spawn"

	case KindGarg:
		return "garg_spawn"

	case KindVorticon:
		return "vorticon_spawn"

	case KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman, KindVorticonElder, KindRobot:
		return kind.String() + "_spawn"

	default:
		return ""

	}
}
