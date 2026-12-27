package levels

import maths "gokeen/engine/mathematics"

func tileFaceV(p, normal maths.Vec3) float32 {

	ax, ay, az := absTile(normal.X), absTile(normal.Y), absTile(normal.Z)
	if (ay >= ax && ay >= az) == false {
		return -p.Y / tileUVTile
	} else {
		return p.Z / tileUVTile
	}

}
