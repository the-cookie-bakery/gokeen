package arena

import maths "gokeen/engine/mathematics"

func shimmerBoxCorners(center, size maths.Vec3) []maths.Vec3 {

	hx, hy, hz := size.X*0.5, size.Y*0.5, size.Z*0.5
	return []maths.Vec3{
		center.Add(maths.V3(-hx, -hy, -hz)), center.Add(maths.V3(hx, -hy, -hz)),
		center.Add(maths.V3(hx, -hy, hz)), center.Add(maths.V3(-hx, -hy, hz)),
		center.Add(maths.V3(-hx, hy, -hz)), center.Add(maths.V3(hx, hy, -hz)),
		center.Add(maths.V3(hx, hy, hz)), center.Add(maths.V3(-hx, hy, hz)),
	}

}
