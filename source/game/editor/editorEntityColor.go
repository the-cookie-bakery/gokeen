package editor

import "gokeen/engine/ui"

func editorEntityColor(type_name string) ui.Color {
	return editorEntityMeta(type_name).Color
}
