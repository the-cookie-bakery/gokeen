package editor

import maths "gokeen/engine/mathematics"

func boxCorners(center, size maths.Vec3) [8]maths.Vec3 {

	hx, hy, hz := size.X*0.5, size.Y*0.5, size.Z*0.5
	return [8]maths.Vec3{
		center.Add(maths.V3(-hx, -hy, -hz)), center.Add(maths.V3(hx, -hy, -hz)),
		center.Add(maths.V3(hx, -hy, hz)), center.Add(maths.V3(-hx, -hy, hz)),
		center.Add(maths.V3(-hx, hy, -hz)), center.Add(maths.V3(hx, hy, -hz)),
		center.Add(maths.V3(hx, hy, hz)), center.Add(maths.V3(-hx, hy, hz)),
	}

}
