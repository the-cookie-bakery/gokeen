package assets

import "gokeen/engine/animations"

func decodeSkeleton(d *decoder) animations.Skeleton {

	s := animations.Skeleton{ID: animations.SkeletonID(d.str()), Name: d.str()}
	n := d.count()
	s.Bones = make([]animations.Bone, n)
	for i := 0; i < n; i++ {
		s.Bones[i] = animations.Bone{
			Name:        d.str(),
			Parent:      d.i32(),
			Local:       d.transform(),
			InverseBind: d.mat4(),
		}
	}
	return s

}
