package assets

func decodeTexture(d *decoder) Texture {

	t := Texture{
		ID:     TextureID(d.str()),
		Name:   d.str(),
		Width:  d.u32(),
		Height: d.u32(),
		Format: TextureFormat(d.u8()),
	}
	n := d.count()
	t.Data = append([]byte(nil), d.bytes(n)...)
	return t

}
