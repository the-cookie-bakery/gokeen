package session

func isVorticonSpawnPoint(point_kind string) bool {
	switch point_kind {

	case "vorticon_spawn", "vorticon", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn":
		return true

	default:
		return false

	}
}
