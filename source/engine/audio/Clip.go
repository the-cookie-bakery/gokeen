package audio

// Clip is a decoded PCM clip accepted by the mixer. Runtime asset adapters
// convert content-pack clips into this engine-neutral form.
type Clip struct {
	ID       ClipID
	Name     string
	Channels uint8
	Rate     uint32
	PCM      []byte
}
