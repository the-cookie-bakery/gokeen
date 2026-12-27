package arena

import maths "gokeen/engine/mathematics"

func portalInFrustum(vp maths.Mat4, l portalLinkDef) bool {

	center := l.center
	right := portalRight(l.srcYaw).Scale(l.w * 0.5)
	up := maths.V3(0, l.h*0.5, 0)
	points := [5]maths.Vec3{
		center,
		center.Add(right).Add(up), center.Sub(right).Add(up),
		center.Add(right).Sub(up), center.Sub(right).Sub(up),
	}
	any := false
	for _, p := range points {

		x := vp[0]*p.X + vp[4]*p.Y + vp[8]*p.Z + vp[12]
		y := vp[1]*p.X + vp[5]*p.Y + vp[9]*p.Z + vp[13]
		z := vp[2]*p.X + vp[6]*p.Y + vp[10]*p.Z + vp[14]
		w := vp[3]*p.X + vp[7]*p.Y + vp[11]*p.Z + vp[15]
		if w <= 0.001 {
			continue
		}
		nx, ny, nz := x/w, y/w, z/w
		if nx >= -1.35 && nx <= 1.35 && ny >= -1.35 && ny <= 1.35 && nz >= -0.15 && nz <= 1.1 {

			any = true
			break

		}

	}
	return any

}
