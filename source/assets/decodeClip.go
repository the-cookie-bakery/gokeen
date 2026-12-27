package assets

import "gokeen/engine/animations"

func decodeClip(d *decoder) animations.Clip {

	c := animations.Clip{
		ID:       animations.ClipID(d.str()),
		Name:     d.str(),
		Duration: d.f32(),
		Loop:     d.boolean(),
	}
	n := d.count()
	c.Tracks = make([]animations.BoneTrack, n)
	for i := 0; i < n; i++ {

		t := &c.Tracks[i]
		t.Bone = d.i32()
		pn := d.count()
		t.Position = make([]animations.VectorKey, pn)
		for j := 0; j < pn; j++ {
			t.Position[j] = animations.VectorKey{Time: d.f32(), Value: d.vec3()}
		}
		sn := d.count()
		t.Scale = make([]animations.VectorKey, sn)
		for j := 0; j < sn; j++ {
			t.Scale[j] = animations.VectorKey{Time: d.f32(), Value: d.vec3()}
		}
		rn := d.count()
		t.Rotation = make([]animations.QuatKey, rn)
		for j := 0; j < rn; j++ {
			t.Rotation[j] = animations.QuatKey{Time: d.f32(), Value: d.quat()}
		}

	}
	return c

}
