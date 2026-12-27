package editor

import maths "gokeen/engine/mathematics"

func projectWorld(vp maths.Mat4, cam_pos, forward, pos maths.Vec3, w, h float32) (float32, float32, bool) {

	to := pos.Sub(cam_pos)
	if to.Dot(forward) > 0.05 {

		ndc := vp.TransformPoint(pos)
		if (ndc.Z < 0 || ndc.Z > 1) == false {

			x := (ndc.X*0.5 + 0.5) * w
			y := (ndc.Y*0.5 + 0.5) * h
			if (x < -120 || x > w+120 || y < -120 || y > h+120) == false {
				return x, y, true
			} else {
				return 0, 0, false
			}

		} else {
			return 0, 0, false
		}

	} else {
		return 0, 0, false
	}

}
