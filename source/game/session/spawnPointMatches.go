package session

// spawnPointMatches recognizes both authored element names (keen_spawn) and
// legacy placement kinds (yorp).
func spawnPointMatches(point_kind string, actor_kind ActorKind) bool {
	switch actor_kind {

	case KindKeen:
		return point_kind == "keen_spawn" || point_kind == "keen"

	case KindYorp:
		return point_kind == "yorp_spawn" || point_kind == "yorp"

	case KindGarg:
		return point_kind == "garg_spawn" || point_kind == "garg"

	case KindVorticon:
		return point_kind == "vorticon_spawn" || point_kind == "vorticon" || point_kind == "vorticon_guard_spawn"

	case KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman, KindVorticonElder, KindRobot:
		return point_kind == actor_kind.String()+"_spawn" || point_kind == actor_kind.String()

	default:
		return false

	}
}
