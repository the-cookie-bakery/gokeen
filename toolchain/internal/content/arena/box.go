package arena

func box(slot Slot, x0, y0, z0, x1, y1, z1 float32) primitive {

	min, max := sortedBounds(x0, y0, z0, x1, y1, z1)
	return primitive{kind: "box", slot: slot, min: min, max: max}

}
