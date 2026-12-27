package assets

func encodeMesh(e *encoder, m Mesh) {

	e.str(string(m.ID))
	e.str(m.Name)
	e.vec3(m.Bounds.Min)
	e.vec3(m.Bounds.Max)
	e.u32(uint32(len(m.Vertices)))
	for _, v := range m.Vertices {

		e.vec3(v.Position)
		e.vec3(v.Normal)
		e.vec2(v.UV0)
		e.vec2(v.UV1)
		for _, c := range v.Color {
			e.u8(c)
		}
		for _, b := range v.BoneIndices {
			e.u8(b)
		}
		for _, w := range v.BoneWeights {
			e.f32(w)
		}

	}
	e.u32(uint32(len(m.Indices)))
	for _, idx := range m.Indices {
		e.u32(idx)
	}
	e.u32(uint32(len(m.Submeshes)))
	for _, s := range m.Submeshes {

		e.str(string(s.Material))
		e.u32(s.IndexStart)
		e.u32(s.IndexCount)

	}
	e.str(string(m.Skeleton))

}
