package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"
import "gokeen/levels"
import "strings"

func editorEntityMeta(type_name string) editorEntityInfo {
	switch type_name {

	case "spaceship":
		return editorEntityInfo{
			Display: "SPACESHIP", Shape: "BOX", SizeLabel: "4X3X7",
			Footprint: maths.V3(4, 3, 7), Color: ui.RGB(.85, .91, 1), SortVolume: 84,
		}

	case "keen_spawn":
		return editorEntityInfo{
			Display: "KEEN SPAWN", Shape: "CAPSULE", SizeLabel: "1X2X1",
			Footprint: maths.V3(1, 2, 1), Color: ui.RGB(0.38, 0.88, 0.55), SortVolume: 2,
		}

	case "yorp_spawn":
		return editorEntityInfo{
			Display: "YORP SPAWN", Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.95, 0.45, 0.30), SortVolume: 1,
		}

	case "garg_spawn":
		return editorEntityInfo{
			Display: "GARG SPAWN", Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.86, 0.24, 0.44), SortVolume: 1,
		}

	case "vorticon_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "robot_spawn":
		return editorEntityInfo{
			Display: strings.ToUpper(strings.ReplaceAll(type_name, "_", " ")), Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.28, 0.58, 0.95), SortVolume: 1,
		}

	case "checkpoint":
		return editorEntityInfo{
			Display: "CHECKPOINT", Shape: "ZONE", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.36, 0.68, 0.98), SortVolume: 12,
		}

	case "level_exit", "exit":
		return editorEntityInfo{
			Display: "LEVEL EXIT", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.98, 0.72, 0.24), SortVolume: 12,
		}

	case "sublevel_door":
		return editorEntityInfo{
			Display: "SUBLEVEL DOOR", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.98, 0.56, 0.22), SortVolume: 12,
		}

	case "transport_door":
		return editorEntityInfo{
			Display: "TRANSPORT DOOR", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.78, 0.44, 0.98), SortVolume: 12,
		}

	case "key_door":
		return editorEntityInfo{
			Display: "KEY DOOR", Shape: "DOOR", SizeLabel: "2X4X2",
			Footprint: maths.V3(2, 4, 2), Color: ui.RGB(0.98, 0.86, 0.28), SortVolume: 3,
		}

	case "switch":
		return editorEntityInfo{
			Display: "SWITCH", Shape: "ZONE", SizeLabel: "1X2X1",
			Footprint: maths.V3(1, 2, 1), Color: ui.RGB(0.42, 0.96, 0.72), SortVolume: 2,
		}

	case "elevator":
		return editorEntityInfo{
			Display: "ELEVATOR", Shape: "TILE", SizeLabel: "2X1X2",
			Footprint: maths.V3(2, 1, 2), Color: ui.RGB(0.62, 0.72, 0.96), SortVolume: 4,
		}

	case levels.TileFloor:
		return editorEntityInfo{
			Display: "FLOOR TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.42, 0.62, 0.78), SortVolume: 1,
		}

	case levels.TileWall:
		return editorEntityInfo{
			Display: "WALL TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.76, 0.42, 0.38), SortVolume: 1,
		}

	case levels.TileRamp:
		return editorEntityInfo{
			Display: "RAMP TILE", Shape: "RAMP", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.28, 0.72, 0.66), SortVolume: 1,
		}

	case levels.TileCover:
		return editorEntityInfo{
			Display: "COVER TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.86, 0.62, 0.22), SortVolume: 1,
		}

	case levels.TileTunnel:
		return editorEntityInfo{
			Display: "TUNNEL TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.58, 0.42, 0.86), SortVolume: 1,
		}

	case levels.TileHigh:
		return editorEntityInfo{
			Display: "HIGH TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.66, 0.52, 0.32), SortVolume: 1,
		}

	case levels.TileFire:
		return editorEntityInfo{
			Display: "FIRE", Shape: "TRIGGER", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(1, .42, .05), SortVolume: 1,
		}

	case levels.TileWater:
		return editorEntityInfo{
			Display: "FREEZING WATER", Shape: "TRIGGER", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(.2, .75, 1), SortVolume: 1,
		}

	case levels.TilePatPat:
		return editorEntityInfo{
			Display: "PAT PAT", Shape: "TRIGGER", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(.8, .25, .95), SortVolume: 1,
		}

	case levels.TileHazard:
		return editorEntityInfo{
			Display: "HAZARD TILE", Shape: "TRIGGER", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.96, 0.22, 0.18), SortVolume: 1,
		}

	case levels.TilePlatform:
		return editorEntityInfo{
			Display: "PLATFORM TILE", Shape: "PLATFORM", SizeLabel: "1XxX1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.48, 0.84, 0.72), SortVolume: 1,
		}

	case levels.TilePole:
		return editorEntityInfo{
			Display: "POLE TILE", Shape: "POLE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.88, 0.88, 0.94), SortVolume: 1,
		}

	default:
		return editorEntityInfo{
			Display: type_name, Shape: "ENTITY", SizeLabel: "?",
			Color: ui.ColorWhite,
		}

	}
}
