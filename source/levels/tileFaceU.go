package levels

import maths "gokeen/engine/mathematics"

func tileFaceU(p, normal maths.Vec3) float32 {

	ax, ay, az := absTile(normal.X), absTile(normal.Y), absTile(normal.Z)
	if ay >= ax && ay >= az {
		return p.X / tileUVTile
	} else if ax >= az {
		return p.Z / tileUVTile
	} else {
		return p.X / tileUVTile
	}

}
