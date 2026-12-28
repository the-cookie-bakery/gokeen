package levels

// BuiltinEntityTypes lists the types offered by the editor palette.
func BuiltinEntityTypes() []EntityDefinition {

	r := BuiltinRegistry()
	out := r.Types()
	// Stable order for the editor palette.
	order := []string{
		"keen_spawn", "yorp_spawn", "garg_spawn", "robot_spawn",
		"vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "checkpoint",
		"level_exit", "sublevel_door", "transport_door", "key_door",
		"switch", "elevator", "spaceship",
	}
	by_type := make(map[string]EntityDefinition, len(out))
	for _, def := range out {
		by_type[def.Type] = def
	}
	sorted := make([]EntityDefinition, 0, len(order))
	for _, t := range order {
		if def, ok := by_type[t]; ok == true {
			sorted = append(sorted, def)
		}
	}
	return sorted

}
