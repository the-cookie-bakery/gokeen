//go:build linux

package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"
import "fmt"
import "unsafe"

func CreateWindow(title string, width, height int, is_fullscreen bool) (*Window, error) {

	c_title := C.CString(title)
	defer C.free(unsafe.Pointer(c_title))
	full := C.int(0)
	if is_fullscreen == true {
		full = 1
	}
	ptr := C.gk_create_window(c_title, C.int(width), C.int(height), full)
	if ptr != nil {
		return &Window{ptr: ptr}, nil
	} else {
		return nil, fmt.Errorf("sdl2.CreateWindow: SDL create window failed: %s", C.GoString(C.gk_error()))
	}

}
