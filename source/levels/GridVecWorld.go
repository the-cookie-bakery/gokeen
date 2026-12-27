package levels

import maths "gokeen/engine/mathematics"

func GridVecWorld(v maths.Vec3) bool {
	return GridWorld(v.X) && GridWorld(v.Y) && GridWorld(v.Z)
}
