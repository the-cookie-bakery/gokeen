package editor

import "gokeen/levels"
import "fmt"
import "strconv"
import "strings"

func entityPropFields(e levels.EntitySpec) ([]editorField, error) {

	fields := []editorField{
		{Key: "px", Label: "POSITION X", Value: fmtFloat(e.Transform.Position[0]), Kind: edFieldFloat},
		{Key: "py", Label: "POSITION Y", Value: fmtFloat(e.Transform.Position[1]), Kind: edFieldFloat},
		{Key: "pz", Label: "POSITION Z", Value: fmtFloat(e.Transform.Position[2]), Kind: edFieldFloat},
		{Key: "ry", Label: "ROTATION Y (DEG)", Value: fmtFloat(e.Transform.Rotation[1]), Kind: edFieldFloat},
		{Key: "script", Label: "SCRIPT MODULE ID (OPTIONAL)", Value: e.Script, Kind: edFieldText},
	}
	switch e.Type {

	case "spaceship":
		props, err := levels.DecodeEntityProps[levels.SpaceshipProps](e)
		if err == nil {

			value := "NO"
			if props.Wrecked == true {
				value = "YES"
			}
			fields = append(fields, editorField{Key: "wrecked", Label: "WRECKED", Value: value, Kind: edFieldBool})

		} else {
			return nil, err
		}

	case "keen_spawn":
		props, err := levels.DecodeEntityProps[levels.SpawnProps](e)
		if err == nil {
			fields = append(fields, editorField{Key: "slot", Label: "CO-OP SLOT (1-4)", Value: strconv.Itoa(props.Slot), Kind: edFieldInt})
		} else {
			return nil, err
		}

	case "yorp_spawn", "garg_spawn", "vorticon_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "robot_spawn":
		// Only the transform fields are editable.

	case "checkpoint":
		props, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
		if err == nil {

			fields = appendVolumeFields(fields, props.VolumeProps)
			val := "NO"
			if props.SavesState() == true {
				val = "YES"
			}
			fields = append(fields, editorField{Key: "save_state", Label: "SAVE STATE ON TOUCH", Value: val, Kind: edFieldBool})

		} else {
			return nil, err
		}

	case "exit", "level_exit":
		props, err := levels.DecodeEntityProps[levels.ExitProps](e)
		if err == nil {

			fields = append(fields, editorField{Key: "target_level", Label: "TARGET LEVEL (BLANK = END)", Value: props.TargetLevel, Kind: edFieldText})
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	case "sublevel_door":
		props, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
		if err == nil {

			fields = append(fields,
				editorField{Key: "target_level", Label: "TARGET LEVEL", Value: props.TargetLevel, Kind: edFieldText},
				editorField{Key: "target_spawn", Label: "TARGET SPAWN ID", Value: props.TargetSpawn, Kind: edFieldText},
				editorField{Key: "return_spawn", Label: "RETURN SPAWN ID", Value: props.ReturnSpawn, Kind: edFieldText},
			)
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	case "transport_door":
		props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
		if err == nil {

			tx, ty, tz := "", "", ""
			if props.TargetPosition != nil {

				tx = fmtFloat(props.TargetPosition[0])
				ty = fmtFloat(props.TargetPosition[1])
				tz = fmtFloat(props.TargetPosition[2])

			}
			try := ""
			if props.TargetRotation != nil {
				try = fmtFloat(props.TargetRotation[1])
			}
			ex, ey, ez, ery := "", "", "", ""
			if props.ExitPosition != nil {
				ex, ey, ez = fmtFloat(props.ExitPosition[0]), fmtFloat(props.ExitPosition[1]), fmtFloat(props.ExitPosition[2])
			}
			if props.ExitRotation != nil {
				ery = fmtFloat(props.ExitRotation[1])
			}
			fields = append(fields,
				editorField{Key: "link", Label: "LINKED DOOR ID (PAIRED PORTAL)", Value: props.Link, Kind: edFieldText},
				editorField{Key: "exit_x", Label: "OWN EXIT X (OR ARRIVAL HERE)", Value: ex, Kind: edFieldOptionalFloat},
				editorField{Key: "exit_y", Label: "EXIT Y (FEET)", Value: ey, Kind: edFieldOptionalFloat},
				editorField{Key: "exit_z", Label: "EXIT Z", Value: ez, Kind: edFieldOptionalFloat},
				editorField{Key: "exit_ry", Label: "EXIT FACING YAW", Value: ery, Kind: edFieldOptionalFloat},
				editorField{Key: "target_x", Label: "ONE-WAY TARGET X (NO LINK)", Value: tx, Kind: edFieldOptionalFloat},
				editorField{Key: "target_y", Label: "TARGET Y", Value: ty, Kind: edFieldOptionalFloat},
				editorField{Key: "target_z", Label: "TARGET Z", Value: tz, Kind: edFieldOptionalFloat},
				editorField{Key: "target_ry", Label: "TARGET FACING YAW", Value: try, Kind: edFieldOptionalFloat},
				editorField{Key: "cooldown", Label: "COOLDOWN SECONDS", Value: fmtFloat(props.Cooldown), Kind: edFieldFloat},
			)
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	case "key_door":
		props, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
		if err == nil {

			fields = append(fields, editorField{Key: "key", Label: "KEYCARD (A-H OR YELLOW/RED/GREEN/BLUE/MAGENTA/ORANGE/BROWN/CYAN)", Value: props.Key, Kind: edFieldText})
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	case "switch":
		props, err := levels.DecodeEntityProps[levels.SwitchProps](e)
		if err == nil {

			once := "NO"
			if props.Once == true {
				once = "YES"
			}
			fields = append(fields,
				editorField{Key: "link", Label: "LINKED DOOR/ELEVATOR ID", Value: props.Link, Kind: edFieldText},
				editorField{Key: "cooldown", Label: "COOLDOWN SECONDS", Value: fmtFloat(props.Cooldown), Kind: edFieldFloat},
				editorField{Key: "once", Label: "ONE-SHOT SWITCH", Value: once, Kind: edFieldBool},
			)
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	case "elevator":
		props, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
		if err == nil {

			first := props.TargetPosition
			extra := ""
			if len(props.Path) > 0 {

				first = props.Path[0].Position
				parts := make([]string, 0, len(props.Path)-1)
				for _, wp := range props.Path[1:] {
					parts = append(parts, fmt.Sprintf("%s,%s,%s", fmtFloat(wp.Position[0]), fmtFloat(wp.Position[1]), fmtFloat(wp.Position[2])))
				}
				extra = strings.Join(parts, ";")

			}
			activation := props.Activation
			if activation == "" {
				activation = levels.ElevatorActivationRider
			}
			mode := props.Mode
			if mode == "" {
				mode = levels.ElevatorModePingPong
			}
			fields = append(fields,
				editorField{Key: "target_x", Label: "WAYPOINT 1 X", Value: fmtFloat(first[0]), Kind: edFieldFloat},
				editorField{Key: "target_y", Label: "WAYPOINT 1 Y", Value: fmtFloat(first[1]), Kind: edFieldFloat},
				editorField{Key: "target_z", Label: "WAYPOINT 1 Z", Value: fmtFloat(first[2]), Kind: edFieldFloat},
				editorField{Key: "extra_path", Label: "MORE WAYPOINTS X,Y,Z;X,Y,Z", Value: extra, Kind: edFieldText},
				editorField{Key: "activation", Label: "ACTIVATION RIDER/SWITCH/AUTO", Value: activation, Kind: edFieldText},
				editorField{Key: "mode", Label: "MODE PING_PONG/LOOP", Value: mode, Kind: edFieldText},
				editorField{Key: "speed", Label: "SPEED METRES/SEC", Value: fmtFloat(props.Speed), Kind: edFieldFloat},
				editorField{Key: "wait", Label: "END WAIT SECONDS", Value: fmtFloat(props.Wait), Kind: edFieldFloat},
			)
			fields = appendVolumeFields(fields, props.VolumeProps)

		} else {
			return nil, err
		}

	default:
		return nil, fmt.Errorf("editor.EntityPropFields: Entity type %q has no editable properties", e.Type)

	}
	return fields, nil

}
