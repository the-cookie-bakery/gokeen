package gameharness

import "gokeen/harness"
import "gokeen/levels"
import "fmt"
import "math"

func validateTilePayload(authority Authority, payload TilePayload) *harness.Rejection {

	position, ok := gridCellFrom(payload.Position)
	if ok == true {

		for _, angle := range payload.Rotation {
			if math.IsNaN(float64(angle)) || math.IsInf(float64(angle), 0) {
				return rejection("invalid_placement", "tile rotation is not finite")
			}
		}
		if payload.Rotation[0] == 0 && payload.Rotation[2] == 0 {

			yaw := int(math.Round(float64(payload.Rotation[1])))
			if math.Abs(float64(payload.Rotation[1])-float64(yaw)) <= 0.001 && yaw%90 == 0 {

				if payload.Position[1] < -64 || payload.Position[1] > 256 {
					return rejection("invalid_placement", "tile height is outside the supported range")
				}
				center := levels.Vec3{float32(position.X) + 0.5, float32(position.Y) + 0.5, float32(position.Z) + 0.5}
				if authority.Region == nil || authority.Region.Contains(center) == true {
					return nil
				} else {
					return rejection("outside_region", fmt.Sprintf("tile %v is outside the permitted build region", payload.Position))
				}

			} else {
				return rejection("invalid_placement", "tile yaw must be a multiple of 90 degrees")
			}

		} else {
			return rejection("invalid_placement", "tiles only accept yaw rotation")
		}

	} else {
		return rejection("invalid_placement", "tile position must be on the 1 m grid")
	}

}
