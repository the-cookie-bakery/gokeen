package editor

import "gokeen/levels"
import "strings"

func editorTileMeta(t levels.TileSpec) editorEntityInfo {

	if (t.Kind == levels.TileLight && t.Light != nil) == false {

		info := editorEntityMeta(t.Kind)
		if t.Variant != "" {
			info.Display = strings.ToUpper(strings.ReplaceAll(t.Variant, "_", " "))
		}
		return info

	} else {
		return editorLightMeta(t.Light.Type, t.Light.Visible)
	}

}
