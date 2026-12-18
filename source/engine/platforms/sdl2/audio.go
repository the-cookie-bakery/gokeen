package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// AudioDevice is a queued SDL audio output at 48 kHz signed 16-bit stereo.
type AudioDevice struct {
	closed bool
}

// OpenAudio opens the default output device. Callers should treat an error as
// "run without audio" rather than failing startup.
func OpenAudio() (*AudioDevice, error) {
	if C.gk_audio_open(48000, 2) != 0 {
		return nil, fmt.Errorf("SDL audio open failed: %s", C.GoString(C.gk_error()))
	}
	return &AudioDevice{}, nil
}

func (d *AudioDevice) Queue(pcm []byte) error {
	if d == nil || d.closed || len(pcm) == 0 {
		return nil
	}
	if C.gk_audio_queue((*C.uint8_t)(unsafe.Pointer(&pcm[0])), C.int(len(pcm))) != 0 {
		return fmt.Errorf("SDL audio queue failed: %s", C.GoString(C.gk_error()))
	}
	return nil
}

func (d *AudioDevice) QueuedBytes() int {
	if d == nil || d.closed {
		return 0
	}
	return int(C.gk_audio_queued())
}

func (d *AudioDevice) Clear() {
	if d == nil || d.closed {
		return
	}
	C.gk_audio_clear()
}

func (d *AudioDevice) Pause(paused bool) {
	if d == nil || d.closed {
		return
	}
	value := C.int(0)
	if paused {
		value = 1
	}
	C.gk_audio_pause(value)
}

func (d *AudioDevice) Close() error {
	if d == nil || d.closed {
		return nil
	}
	d.closed = true
	C.gk_audio_close()
	return nil
}
