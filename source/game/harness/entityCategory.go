package gameharness

func entityCategory(entity_type string) string {

	switch entity_type {

	case "pickup":
		return "item"

	case "key_door", "transport_door", "sublevel_door", "exit", "level_exit":
		return "door"

	case "showcase":
		return "decor"

	case "keen_spawn", "yorp_spawn", "garg_spawn", "robot_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_spawn":
		return "spawn"

	}
	return "gameplay"

}
