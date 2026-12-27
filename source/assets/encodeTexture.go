package assets

func encodeTexture(e *encoder, t Texture) {

	e.str(string(t.ID))
	e.str(t.Name)
	e.u32(t.Width)
	e.u32(t.Height)
	e.u8(uint8(t.Format))
	e.u32(uint32(len(t.Data)))
	e.bytes(t.Data)

}
