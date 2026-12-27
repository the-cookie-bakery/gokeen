package editor

import "gokeen/assets"
import "gokeen/levels"

// editorPaletteForMode filters palette entries by mode-specific categories.
func editorPaletteForMode(pack *assets.Pack, styleID string, mode levels.Mode) []editorPaletteEntry {
	return editorPaletteWithMode(pack, styleID, mode)
}
