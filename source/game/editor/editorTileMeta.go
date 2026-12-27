package editor

import "gokeen/levels"

func editorTileMeta(t levels.TileSpec) editorEntityInfo {

	if (t.Kind == levels.TileLight && t.Light != nil) == false {
		return editorEntityMeta(t.Kind)
	} else {
		return editorLightMeta(t.Light.Type, t.Light.Visible)
	}

}
