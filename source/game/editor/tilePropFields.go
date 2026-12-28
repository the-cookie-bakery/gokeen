package editor

import "gokeen/levels"

func tilePropFields(t levels.TileSpec) []editorField {

	fields := []editorField{
		{Key: "px", Label: "TILE POSITION X", Value: fmtFloat(t.Position[0]), Kind: edFieldFloat},
		{Key: "py", Label: "TILE POSITION Y", Value: fmtFloat(t.Position[1]), Kind: edFieldFloat},
		{Key: "pz", Label: "TILE POSITION Z", Value: fmtFloat(t.Position[2]), Kind: edFieldFloat},
	}
	if t.Kind == levels.TileLight {

		l := levels.DefaultTileLight(levels.LightWarm, false)
		if t.Light != nil {
			l = *t.Light
		}
		visible := "NO"
		if l.Visible == true {
			visible = "YES"
		}
		return append(fields,
			editorField{Key: "light_type", Label: "LIGHT TYPE (WARM/COOL/ALIEN)", Value: l.Type, Kind: edFieldText},
			editorField{Key: "light_visible", Label: "VISIBLE LAMP BLOCK", Value: visible, Kind: edFieldBool},
			editorField{Key: "light_r", Label: "LIGHT COLOR R", Value: fmtFloat(l.Color[0]), Kind: edFieldFloat},
			editorField{Key: "light_g", Label: "LIGHT COLOR G", Value: fmtFloat(l.Color[1]), Kind: edFieldFloat},
			editorField{Key: "light_b", Label: "LIGHT COLOR B", Value: fmtFloat(l.Color[2]), Kind: edFieldFloat},
			editorField{Key: "light_intensity", Label: "LIGHT INTENSITY", Value: fmtFloat(l.Intensity), Kind: edFieldFloat},
			editorField{Key: "light_range", Label: "LIGHT RANGE (GRID MULTIPLE)", Value: fmtFloat(l.Range), Kind: edFieldFloat},
		)

	}
	return append(fields,
		editorField{Key: "ry", Label: "ROTATION Y (0/90/180/270)", Value: fmtFloat(t.Rotation[1]), Kind: edFieldFloat},
		editorField{Key: "kind", Label: "TILE KIND (FLOOR/WALL/RAMP/COVER/TUNNEL/HIGH/HAZARD/PLATFORM/POLE)", Value: t.Kind, Kind: edFieldText},
		editorField{Key: "variant", Label: "VARIANT (BLANK FOR STYLE DEFAULT)", Value: t.Variant, Kind: edFieldText},
	)

}
