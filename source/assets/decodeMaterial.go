package assets

func decodeMaterial(d *decoder) Material {

	m := Material{ID: MaterialID(d.str()), Name: d.str()}
	for i := range m.BaseColor {
		m.BaseColor[i] = d.f32()
	}
	for i := range m.Specular {
		m.Specular[i] = d.f32()
	}
	m.Shininess = d.f32()
	for i := range m.Emissive {
		m.Emissive[i] = d.f32()
	}
	m.AlphaMode = AlphaMode(d.u8())
	m.AlphaCutoff = d.f32()
	m.DoubleSided = d.boolean()
	n := d.count()
	m.Layers = make([]MaterialLayer, n)
	for i := 0; i < n; i++ {
		m.Layers[i] = MaterialLayer{
			Texture: TextureID(d.str()),
			UVSet:   d.u8(),
			Blend:   BlendMode(d.u8()),
			Flags:   d.u32(),
		}
	}
	return m

}
