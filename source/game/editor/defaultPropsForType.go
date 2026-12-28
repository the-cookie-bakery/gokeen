package editor

import maths "gokeen/engine/mathematics"
import "gokeen/levels"
import "encoding/json"
import "fmt"

func defaultPropsForType(type_name string, level *levels.Level, pos maths.Vec3) (json.RawMessage, error) {

	box := &levels.Vec3{2, 3, 2}
	var props any
	switch type_name {

	case "spaceship":
		props = levels.SpaceshipProps{}

	case "keen_spawn":
		slot := 1
		used := make(map[int]bool)
		for _, e := range level.Entities {

			if e.Type != "keen_spawn" {
				continue
			}
			if p, err := levels.DecodeEntityProps[levels.SpawnProps](e); err == nil && p.Slot > 0 {
				used[p.Slot] = true
			}

		}
		for candidate := 1; candidate <= 4; candidate++ {
			if used[candidate] == false {

				slot = candidate
				break

			}
		}
		props = levels.SpawnProps{Slot: slot}

	case "yorp_spawn", "garg_spawn", "vorticon_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "robot_spawn":
		props = levels.EmptyProps{}

	case "checkpoint":
		props = levels.CheckpointProps{VolumeProps: levels.VolumeProps{Size: box}}

	case "level_exit", "exit":
		props = levels.ExitProps{VolumeProps: levels.VolumeProps{Size: box}}

	case "sublevel_door":
		props = levels.SublevelDoorProps{VolumeProps: levels.VolumeProps{Size: box}}

	case "transport_door":
		// A freshly placed door is a one-way portal whose default exit sits one
		// grid cell in front of it. Link it to another door in the property
		// editor for a paired portal.
		start := levels.Vec3{pos.X, pos.Y, pos.Z}
		props = levels.TransportDoorProps{
			VolumeProps:    levels.VolumeProps{Size: box},
			TargetPosition: &start,
			ExitPosition:   &start,
			Cooldown:       1,
		}

	case "key_door":
		size := &levels.Vec3{2, 4, 2}
		props = levels.KeyDoorProps{VolumeProps: levels.VolumeProps{Size: size}, Key: "d"}

	case "switch":
		link := ""
		for _, e := range level.Entities {
			if e.Type == "key_door" || e.Type == "elevator" {

				link = e.ID
				break

			}
		}
		if link != "" {

			size := &levels.Vec3{1, 2, 1}
			props = levels.SwitchProps{VolumeProps: levels.VolumeProps{Size: size}, Link: link, Cooldown: 0.5}

		} else {
			return nil, fmt.Errorf("editor.DefaultPropsForType: Switch needs a key_door or elevator target in the level")
		}

	case "elevator":
		size := &levels.Vec3{2, 1, 2}
		props = levels.ElevatorProps{
			VolumeProps: levels.VolumeProps{Size: size},
			Path:        []levels.ElevatorWaypoint{{Position: levels.Vec3{pos.X, pos.Y + 3, pos.Z}, Wait: 0.5}},
			Activation:  levels.ElevatorActivationRider,
			Mode:        levels.ElevatorModePingPong,
			Speed:       3, Wait: 0.5,
		}

	default:
		return nil, fmt.Errorf("editor.DefaultPropsForType: Unsupported editor entity type %q", type_name)

	}
	data, err := json.Marshal(props)
	if err == nil {
		return data, nil
	} else {
		return nil, err
	}

}
