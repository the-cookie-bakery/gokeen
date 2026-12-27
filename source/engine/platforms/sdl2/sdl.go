//go:build linux

package sdl2

const (
	EventQuit EventType = iota + 1
	EventKey
	EventMouseMove
	EventMouseButton
	EventMouseWheel
	EventResize
	EventText
)

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2
#include "bridge.h"
*/
