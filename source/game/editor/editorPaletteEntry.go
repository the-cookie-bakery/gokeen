package editor

import "gokeen/assets"

// editorPaletteEntry is one selectable item in the editor sidebar: either a
// gameplay entity or a grid building tile.
type editorPaletteEntry struct {
	Key          string
	Type         string
	Variant      string
	Mesh         assets.Mesh
	IsTile       bool
	LightType    string
	LightVisible bool
	Info         editorEntityInfo
}
