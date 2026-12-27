package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"

func surfaceForNormal(n maths.Vec3) fx.Surface {

	if n.Y > 0.65 {
		return fx.SurfaceFloor
	} else if n.Y < -0.65 {
		return fx.SurfaceCeiling
	} else {
		return fx.SurfaceWall
	}

}
