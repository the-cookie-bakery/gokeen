package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"
import "fmt"

// OpenAudio opens the default output device. Callers should treat an error as
// "run without audio" rather than failing startup.
func OpenAudio() (*AudioDevice, error) {

	if C.gk_audio_open(48000, 2) == 0 {
		return &AudioDevice{}, nil
	} else {
		return nil, fmt.Errorf("sdl2.OpenAudio: SDL audio open failed: %s", C.GoString(C.gk_error()))
	}

}
