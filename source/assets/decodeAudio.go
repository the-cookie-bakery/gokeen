package assets

func decodeAudio(d *decoder) AudioClip {

	a := AudioClip{
		ID:       AudioClipID(d.str()),
		Name:     d.str(),
		Channels: d.u8(),
		Rate:     d.u32(),
	}
	n := d.count()
	a.PCM = append([]byte(nil), d.bytes(n)...)
	return a

}
