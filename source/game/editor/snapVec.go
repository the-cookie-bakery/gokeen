package editor

import maths "gokeen/engine/mathematics"
import "math"

// snapVec floors to the containing grid cell minimum, so the hovered tile,
// tile preview, and placed building block occupy exactly the same cell.
func snapVec(v maths.Vec3, grid float32) maths.Vec3 {

	if grid > 0 {
		return maths.V3(
			float32(math.Floor(float64(v.X/grid)))*grid,
			float32(math.Floor(float64(v.Y/grid)))*grid,
			float32(math.Floor(float64(v.Z/grid)))*grid,
		)
	} else {
		return v
	}

}
