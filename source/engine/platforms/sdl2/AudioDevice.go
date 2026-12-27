package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"
import "fmt"
import "unsafe"

// AudioDevice is a queued SDL audio output at 48 kHz signed 16-bit stereo.
type AudioDevice struct {
	closed bool
}

func (d *AudioDevice) Queue(pcm []byte) error {

	if d == nil || d.closed || len(pcm) == 0 {
		return nil
	} else if C.gk_audio_queue((*C.uint8_t)(unsafe.Pointer(&pcm[0])), C.int(len(pcm))) != 0 {
		return fmt.Errorf("sdl2.AudioDevice.Queue: SDL audio queue failed: %s", C.GoString(C.gk_error()))
	} else {
		return nil
	}

}

func (d *AudioDevice) QueuedBytes() int {

	if (d == nil || d.closed) == false {
		return int(C.gk_audio_queued())
	} else {
		return 0
	}

}

func (d *AudioDevice) Clear() {

	if d == nil || d.closed {
		return
	}
	C.gk_audio_clear()

}

func (d *AudioDevice) Pause(is_paused bool) {

	if d == nil || d.closed {
		return
	}
	value := C.int(0)
	if is_paused == true {
		value = 1
	}
	C.gk_audio_pause(value)

}

func (d *AudioDevice) Close() error {

	if (d == nil || d.closed) == false {

		d.closed = true
		C.gk_audio_close()
		return nil

	} else {
		return nil
	}

}
