package editor

import maths "gokeen/engine/mathematics"

func defaultPreviewSize(type_name string) (maths.Vec3, bool) {

	fp := editorEntityMeta(type_name).Footprint
	if (fp.X <= 0 && fp.Y <= 0 && fp.Z <= 0) == false {
		return fp, true
	} else {
		return maths.Vec3{}, false
	}

}
