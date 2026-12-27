package assets

func encodeMaterial(e *encoder, m Material) {

	e.str(string(m.ID))
	e.str(m.Name)
	for _, f := range m.BaseColor {
		e.f32(f)
	}
	for _, f := range m.Specular {
		e.f32(f)
	}
	e.f32(m.Shininess)
	for _, f := range m.Emissive {
		e.f32(f)
	}
	e.u8(uint8(m.AlphaMode))
	e.f32(m.AlphaCutoff)
	e.boolean(m.DoubleSided)
	e.u32(uint32(len(m.Layers)))
	for _, l := range m.Layers {

		e.str(string(l.Texture))
		e.u8(l.UVSet)
		e.u8(uint8(l.Blend))
		e.u32(l.Flags)

	}

}
