package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"

func appendVisionDot(dst *[]fx.Vertex, center maths.Vec3, size float32, col [4]float32, uv [2]float32) {

	if col[3] <= 0.002 {
		return
	}
	ax := maths.V3(size, 0, 0)
	ay := maths.V3(0, size, 0)
	az := maths.V3(0, 0, size)
	quad := func(u, v maths.Vec3) {

		p0 := center.Sub(u).Sub(v)
		p1 := center.Add(u).Sub(v)
		p2 := center.Add(u).Add(v)
		p3 := center.Sub(u).Add(v)
		*dst = appendVisionVertex(*dst, p0, uv, col)
		*dst = appendVisionVertex(*dst, p1, uv, col)
		*dst = appendVisionVertex(*dst, p2, uv, col)
		*dst = appendVisionVertex(*dst, p0, uv, col)
		*dst = appendVisionVertex(*dst, p2, uv, col)
		*dst = appendVisionVertex(*dst, p3, uv, col)

	}
	quad(ax, ay)
	quad(ax, az)
	quad(ay, az)

}
