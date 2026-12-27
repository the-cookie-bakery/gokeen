package levels

func tileRampHigh(rotation_y float32) tileHighSide {

	yaw := rotation_y
	for yaw < 0 {
		yaw += 360
	}
	switch int(mathRound(yaw/90)) % 4 {

	case 1:
		return tileHighPosX

	case 2:
		return tileHighPosZ

	case 3:
		return tileHighNegX

	default:
		return tileHighNegZ

	}

}
