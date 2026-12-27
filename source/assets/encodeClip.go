package assets

import "gokeen/engine/animations"

func encodeClip(e *encoder, c animations.Clip) {

	e.str(string(c.ID))
	e.str(c.Name)
	e.f32(c.Duration)
	e.boolean(c.Loop)
	e.u32(uint32(len(c.Tracks)))
	for _, t := range c.Tracks {

		e.i32(t.Bone)
		e.u32(uint32(len(t.Position)))
		for _, k := range t.Position {

			e.f32(k.Time)
			e.vec3(k.Value)

		}
		e.u32(uint32(len(t.Scale)))
		for _, k := range t.Scale {

			e.f32(k.Time)
			e.vec3(k.Value)

		}
		e.u32(uint32(len(t.Rotation)))
		for _, k := range t.Rotation {

			e.f32(k.Time)
			e.quat(k.Value)

		}

	}

}
