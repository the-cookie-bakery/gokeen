package arena

import maths "gokeen/engine/mathematics"

func arenaIdleBase(v *Visual, dt float32) []maths.Transform {

	if (v.rigClip == nil || v.rigClip.Duration <= 0) == false {

		v.rigTime += dt
		dur := v.rigClip.Duration
		if v.rigTime >= dur {
			v.rigTime -= dur * float32(int(v.rigTime/dur))
		}
		return v.rig.BasePose(v.rigClip, v.rigTime)

	} else {
		return nil
	}

}
