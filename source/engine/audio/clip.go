package audio

// ClipID identifies an audio clip in the mixer.
type ClipID string

// Clip is a decoded PCM clip accepted by the mixer. Runtime asset adapters
// convert content-pack clips into this engine-neutral form.
type Clip struct {
	ID       ClipID
	Name     string
	Channels uint8
	Rate     uint32
	PCM      []byte
}
