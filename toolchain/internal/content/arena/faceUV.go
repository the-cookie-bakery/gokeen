package arena

import maths "gokeen/engine/mathematics"

func faceUV(p, normal maths.Vec3) maths.Vec2 {

	ax, ay, az := abs32(normal.X), abs32(normal.Y), abs32(normal.Z)
	if ay >= ax && ay >= az {
		return maths.V2(p.X/uvTile, p.Z/uvTile)
	} else if ax >= az {
		return maths.V2(p.Z/uvTile, -p.Y/uvTile)
	} else {
		return maths.V2(p.X/uvTile, -p.Y/uvTile)
	}

}
