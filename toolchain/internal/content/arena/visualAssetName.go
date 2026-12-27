package arena

func visualAssetName(p primitive) string {

	if (p.slot == SlotBorder && p.visualOnly) == false {
		switch p.slot {

		case SlotLampCool:
			return "light-cool"

		case SlotLampAlien:
			return "light-alien"

		default:
			return string(p.slot)

		}
	} else {
		return "skyline"
	}

}
