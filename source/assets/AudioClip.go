package assets

type AudioClip struct {
	ID       AudioClipID
	Name     string
	Channels uint8
	Rate     uint32
	PCM      []byte
}
