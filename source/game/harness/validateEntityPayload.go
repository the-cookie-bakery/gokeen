package gameharness

import "gokeen/harness"
import "math"

func validateEntityPayload(authority Authority, payload EntityPayload) *harness.Rejection {

	if _, ok := gridCellFrom(payload.Position); ok == true {

		if authority.Region == nil || authority.Region.Contains(payload.Position) == true {

			for _, angle := range payload.Rotation {
				if math.IsNaN(float64(angle)) || math.IsInf(float64(angle), 0) {
					return rejection("invalid_placement", "entity rotation is not finite")
				}
			}
			return nil

		} else {
			return rejection("outside_region", "entity is outside the permitted build region")

		}
	} else {
		return rejection("invalid_placement", "entity position must be on the 1 m grid")
	}

}
