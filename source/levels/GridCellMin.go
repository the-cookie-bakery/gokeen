package levels

import maths "gokeen/engine/mathematics"

func GridCellMin(v maths.Vec3) maths.Vec3 {
	return maths.V3(GridFloor(v.X), GridFloor(v.Y), GridFloor(v.Z))
}
