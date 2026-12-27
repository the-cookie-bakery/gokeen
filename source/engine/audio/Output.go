package audio

// Output is the minimal queued PCM sink, implemented by sdl2.AudioDevice.
type Output interface {
	Queue(pcm []byte) error
	QueuedBytes() int
	Clear()
	Pause(bool)
	Close() error
}
