package gameharness

import "gokeen/harness"

func validateItemPayload(authority Authority, payload ItemPayload) *harness.Rejection {

	if _, ok := gridCellFrom(payload.Position); ok == true {

		if authority.Region == nil || authority.Region.Contains(payload.Position) == true {
			return nil
		} else {
			return rejection("outside_region", "item is outside the permitted build region")

		}
	} else {
		return rejection("invalid_placement", "item position must be on the 1 m grid")
	}

}
