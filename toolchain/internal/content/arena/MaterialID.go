package arena

import "gokeen/assets"

func MaterialID(slot Slot) assets.MaterialID {
	switch slot {

	case SlotLampWarm:
		return "arena/material/light/warm"

	case SlotLampCool:
		return "arena/material/light/cool"

	case SlotLampAlien:
		return "arena/material/light/alien"

	default:
		return assets.MaterialID("arena/material/tile/" + string(slot))

	}
}
