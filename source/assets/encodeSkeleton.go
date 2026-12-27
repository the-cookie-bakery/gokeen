package assets

import "gokeen/engine/animations"

func encodeSkeleton(e *encoder, s animations.Skeleton) {

	e.str(string(s.ID))
	e.str(s.Name)
	e.u32(uint32(len(s.Bones)))
	for _, b := range s.Bones {

		e.str(b.Name)
		e.i32(b.Parent)
		e.transform(b.Local)
		e.mat4(b.InverseBind)

	}

}
