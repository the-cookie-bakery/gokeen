//go:build linux

package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"
import "fmt"

func Init() error {

	if C.gk_init() == 0 {
		return nil
	} else {
		return fmt.Errorf("sdl2.Init: SDL init failed: %s", C.GoString(C.gk_error()))
	}

}
