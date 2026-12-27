package editor

import "gokeen/levels"

// editorPaletteEntryAllowed reports whether an entity/tile fits a level mode.
func editorPaletteEntryAllowed(entry editorPaletteEntry, mode levels.Mode) bool {

	if mode == "" {
		return true
	} else if entry.IsTile == true {
		return true
	} else {
		switch entry.Type {

		case "checkpoint", "sublevel_door":
			return mode == levels.ModeCoop || mode == levels.ModeCampaign

		case "yorp_spawn", "garg_spawn", "vorticon_spawn":
			return mode != levels.ModeCampaign || true

		default:
			return true

		}
	}

}
