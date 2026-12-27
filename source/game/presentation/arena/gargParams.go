package arena

import "gokeen/levels"

func gargParams(_ *levels.Level, scale, offset_y float32) gargVisualParams {
	return gargVisualParams{scale: scale, offsetY: offset_y}
}
