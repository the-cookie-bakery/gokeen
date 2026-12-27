package fx

func bloodCellUV(cell uint8) (u0, v0, u1, v1 float32) {

	col := int(cell) % BloodAtlasCols
	row := int(cell) / BloodAtlasCols
	const inset = 1.5
	u0 = (float32(col*BloodCellPixels) + inset) / BloodAtlasSize
	v0 = (float32(row*BloodCellPixels) + inset) / BloodAtlasSize
	u1 = (float32((col+1)*BloodCellPixels) - inset) / BloodAtlasSize
	v1 = (float32((row+1)*BloodCellPixels) - inset) / BloodAtlasSize
	return

}
