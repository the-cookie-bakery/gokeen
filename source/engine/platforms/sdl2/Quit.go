//go:build linux

package sdl2

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
import "C"

func Quit() {
	C.gk_quit()
}
