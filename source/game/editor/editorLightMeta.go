package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"
import "gokeen/levels"

func editorLightMeta(light_type string, is_visible bool) editorEntityInfo {

	name := "WARM"
	col := ui.RGB(1.0, 0.82, 0.52)
	switch light_type {

	case levels.LightCool:
		name = "COOL"
		col = ui.RGB(0.36, 0.86, 1.0)

	case levels.LightAlien:
		name = "ALIEN"
		col = ui.RGB(0.72, 0.40, 1.0)

	}
	display := name + " LIGHT (HIDDEN)"
	shape := "LIGHT"
	if is_visible == true {

		display = name + " LIGHT (VISIBLE)"
		shape = "LAMP"

	}
	return editorEntityInfo{
		Display: display, Shape: shape, SizeLabel: "1X1X1",
		Footprint: maths.V3(1, 1, 1), Color: col, SortVolume: 1,
	}

}
