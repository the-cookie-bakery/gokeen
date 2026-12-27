package fx

func cellUV(cell uint8) (u0, v0, u1, v1 float32) {

	col := int(cell % AtlasCols)
	row := int(cell / AtlasCols)
	pad := float32(0.5) / AtlasSize
	u0 = (float32(col*CellPixels) + 0.5) / AtlasSize
	v0 = (float32(row*CellPixels) + 0.5) / AtlasSize
	u1 = (float32((col+1)*CellPixels) - 0.5) / AtlasSize
	v1 = (float32((row+1)*CellPixels) - 0.5) / AtlasSize
	_ = pad
	return

}
