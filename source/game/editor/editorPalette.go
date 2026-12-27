package editor

import "gokeen/assets"

// editorPalette returns placeable entity types, solid building tiles, and
// transparent/visible light variants available through the level's style
// fallback chain, sorted by size, then shape, then color, then display name.
func editorPalette(pack *assets.Pack, styleID string) []editorPaletteEntry {
	return editorPaletteWithMode(pack, styleID, "")
}
