package arena

import "gokeen/engine/fx"

func visionFlatUV() [2]float32 {

	col := int(fx.CellFlat) % fx.AtlasCols
	row := int(fx.CellFlat) / fx.AtlasCols
	u := (float32(col*fx.CellPixels) + float32(fx.CellPixels)*.5) / fx.AtlasSize
	v := (float32(row*fx.CellPixels) + float32(fx.CellPixels)*.5) / fx.AtlasSize
	return [2]float32{u, v}

}
