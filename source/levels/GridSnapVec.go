package levels

import maths "gokeen/engine/mathematics"

func GridSnapVec(v maths.Vec3) maths.Vec3 {
	return maths.V3(GridSnap(v.X), GridSnap(v.Y), GridSnap(v.Z))
}
