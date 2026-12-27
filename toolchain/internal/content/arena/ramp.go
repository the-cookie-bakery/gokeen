package arena

func ramp(slot Slot, x0, y0, z0, x1, y1, z1 float32, high HighSide) primitive {

	min, max := sortedBounds(x0, y0, z0, x1, y1, z1)
	return primitive{kind: "ramp", slot: slot, min: min, max: max, high: high}

}
