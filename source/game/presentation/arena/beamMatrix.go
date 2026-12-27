package arena

import maths "gokeen/engine/mathematics"

func beamMatrix(start, end maths.Vec3, thickness float32) maths.Mat4 {

	d := end.Sub(start)
	length := d.Length()
	if length >= 1e-4 {

		z := d.Scale(1 / length)
		up := maths.V3(0, 1, 0)
		if z.Y > 0.99 || z.Y < -0.99 {
			up = maths.V3(1, 0, 0)
		}
		x := up.Cross(z).Normalize()
		y := z.Cross(x).Normalize()
		c := start.Add(end).Scale(0.5)
		return maths.Mat4{
			x.X * thickness, x.Y * thickness, x.Z * thickness, 0,
			y.X * thickness, y.Y * thickness, y.Z * thickness, 0,
			z.X * length, z.Y * length, z.Z * length, 0,
			c.X, c.Y, c.Z, 1,
		}

	} else {
		return maths.M4Scale(maths.Vec3{})
	}

}
