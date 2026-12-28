package levels

// BuiltinRegistry builds the shared registry of built-in gameplay entities.
func BuiltinRegistry() *Registry {

	r := NewRegistry()
	must := func(def EntityDefinition) {
		if err := r.Register(def); err != nil {
			panic(err)
		}
	}
	must(EntityDefinition{Type: "keen_spawn", DisplayName: "Keen Spawn", Category: "spawn", Decode: decodeAs[SpawnProps]})
	must(EntityDefinition{Type: "yorp_spawn", DisplayName: "Yorp Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "robot_spawn", DisplayName: "Robot", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "garg_spawn", DisplayName: "Garg Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_spawn", DisplayName: "Vorticon Spawn", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_guard_spawn", DisplayName: "Vorticon Guard", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_grunt_spawn", DisplayName: "Vorticon Grunt", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_ninja_spawn", DisplayName: "Vorticon Ninja", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_woman_spawn", DisplayName: "Vorticon Mother", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "vorticon_elder_spawn", DisplayName: "Vorticon Elder", Category: "spawn", Decode: decodeAs[EmptyProps]})
	must(EntityDefinition{Type: "checkpoint", DisplayName: "Checkpoint", Category: "gameplay", Decode: decodeAs[CheckpointProps]})
	must(EntityDefinition{Type: "exit", DisplayName: "Level Exit", Category: "door", Decode: decodeAs[ExitProps]})
	must(EntityDefinition{Type: "level_exit", DisplayName: "Level Exit", Category: "door", Decode: decodeAs[ExitProps]})
	must(EntityDefinition{Type: "sublevel_door", DisplayName: "Sublevel Door", Category: "door", Decode: decodeAs[SublevelDoorProps]})
	must(EntityDefinition{Type: "transport_door", DisplayName: "Transport Door", Category: "door", Decode: decodeAs[TransportDoorProps]})
	must(EntityDefinition{Type: "key_door", DisplayName: "Key Door", Category: "door", Decode: decodeAs[KeyDoorProps]})
	must(EntityDefinition{Type: "switch", DisplayName: "Switch", Category: "gameplay", Decode: decodeAs[SwitchProps]})
	must(EntityDefinition{Type: "elevator", DisplayName: "Elevator", Category: "gameplay", Decode: decodeAs[ElevatorProps]})
	must(EntityDefinition{Type: "pickup", DisplayName: "Pickup", Category: "item", Decode: decodeAs[PickupProps]})
	must(EntityDefinition{Type: "yorp", DisplayName: "Yorp", Category: "enemy", Decode: decodeAs[YorpProps]})
	must(EntityDefinition{Type: "showcase", DisplayName: "Showcase", Category: "debug", Decode: decodeAs[ShowcaseProps]})
	must(EntityDefinition{Type: "spaceship", DisplayName: "Spaceship", Category: "prop", Decode: decodeAs[SpaceshipProps]})
	must(EntityDefinition{Type: "showcase_sign", DisplayName: "Showcase Sign", Category: "debug", Decode: decodeAs[ShowcaseSignProps]})
	return r

}
