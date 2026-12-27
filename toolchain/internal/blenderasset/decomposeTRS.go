package blenderasset

import maths "gokeen/engine/mathematics"
import "math"

func decomposeTRS(m maths.Mat4) maths.Transform {

	tr := maths.IdentityTransform()
	tr.Position = maths.V3(m[12], m[13], m[14])
	sx := vecLen(maths.V3(m[0], m[1], m[2]))
	sy := vecLen(maths.V3(m[4], m[5], m[6]))
	sz := vecLen(maths.V3(m[8], m[9], m[10]))
	if (sx < 1e-8 || sy < 1e-8 || sz < 1e-8) == false {

		tr.Scale = maths.V3(sx, sy, sz)
		r00, r10, r20 := m[0]/sx, m[1]/sx, m[2]/sx
		r01, r11, r21 := m[4]/sy, m[5]/sy, m[6]/sy
		r02, r12, r22 := m[8]/sz, m[9]/sz, m[10]/sz
		trace := r00 + r11 + r22
		var q maths.Quat
		switch {

		case trace > 0:
			s := float32(math.Sqrt(float64(trace+1)) * 2)
			q.W = 0.25 * s
			q.X = (r21 - r12) / s
			q.Y = (r02 - r20) / s
			q.Z = (r10 - r01) / s

		case r00 > r11 && r00 > r22:
			s := float32(math.Sqrt(float64(1+r00-r11-r22)) * 2)
			q.W = (r21 - r12) / s
			q.X = 0.25 * s
			q.Y = (r01 + r10) / s
			q.Z = (r02 + r20) / s

		case r11 > r22:
			s := float32(math.Sqrt(float64(1+r11-r00-r22)) * 2)
			q.W = (r02 - r20) / s
			q.X = (r01 + r10) / s
			q.Y = 0.25 * s
			q.Z = (r12 + r21) / s

		default:
			s := float32(math.Sqrt(float64(1+r22-r00-r11)) * 2)
			q.W = (r10 - r01) / s
			q.X = (r02 + r20) / s
			q.Y = (r12 + r21) / s
			q.Z = 0.25 * s

		}
		tr.Rotation = q.Normalize()
		return tr

	} else {
		return tr
	}

}
