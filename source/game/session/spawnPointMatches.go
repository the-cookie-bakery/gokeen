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
	case KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman, KindRobot:
		return point_kind == actor_kind.String()+"_spawn" || point_kind == actor_kind.String()

	default:
		return false

	}
}

func isVorticonSpawnPoint(point_kind string) bool {
	switch point_kind {
	case "vorticon_spawn", "vorticon", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn":
		return true
	default:
		return false
	}
}
