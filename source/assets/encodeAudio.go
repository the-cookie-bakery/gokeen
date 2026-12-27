package assets

func encodeAudio(e *encoder, a AudioClip) {

	e.str(string(a.ID))
	e.str(a.Name)
	e.u8(a.Channels)
	e.u32(a.Rate)
	e.u32(uint32(len(a.PCM)))
	e.bytes(a.PCM)

}
