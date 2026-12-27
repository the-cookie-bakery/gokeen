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

type Window struct {
	ptr *C.SDL_Window
}

func (w *Window) Destroy() {
	if w != nil && w.ptr != nil {

		C.gk_destroy_window(w.ptr)
		w.ptr = nil

	}
}

func (w *Window) Poll() (Event, bool) {

	if (w == nil || w.ptr == nil) == false {

		var e C.GKEvent
		if C.gk_poll(&e) != 0 {
			return Event{
				Type:    EventType(e._type),
				Key:     int(e.key),
				Scan:    int(e.scancode),
				Action:  int(e.action),
				Mod:     int(e.mod),
				MouseX:  int(e.mouse_x),
				MouseY:  int(e.mouse_y),
				MouseDX: int(e.mouse_dx),
				MouseDY: int(e.mouse_dy),
				Button:  int(e.button),
				Width:   int(e.width),
				Height:  int(e.height),
				Text:    C.GoString(&e.text[0]),
			}, true
		} else {
			return Event{}, false
		}

	} else {
		return Event{}, false
	}

}

func (w *Window) Size() (int, int) {

	if (w == nil || w.ptr == nil) == false {

		var width, height C.int
		C.gk_window_size(w.ptr, &width, &height)
		return int(width), int(height)

	} else {
		return 0, 0
	}

}

func (w *Window) SetRelativeMouse(is_enabled bool) {

	if w == nil || w.ptr == nil {
		return
	}
	value := C.int(0)
	if is_enabled == true {
		value = 1
	}
	C.gk_set_relative_mouse(w.ptr, value)

}

func (w *Window) SetCursorVisible(is_visible bool) {

	value := C.int(0)
	if is_visible == true {
		value = 1
	}
	C.gk_show_cursor(value)

}

func (w *Window) CaptureMouse() {

	if w == nil || w.ptr == nil {
		return
	}
	C.gk_capture_mouse(w.ptr)

}

func (w *Window) ReleaseMouse() {

	if w == nil || w.ptr == nil {
		return
	}
	C.gk_release_mouse(w.ptr)

}

// RestoreCursor forcibly disables relative mouse mode, releases any pointer
// grab and restores the default arrow cursor. Intended for exit paths.
func (w *Window) RestoreCursor() {
	C.gk_restore_cursor()
}

func (w *Window) SetTitle(title string) {

	if w == nil || w.ptr == nil {
		return
	}
	c_title := C.CString(title)
	defer C.free(unsafe.Pointer(c_title))
	C.gk_set_title(w.ptr, c_title)

}

func (w *Window) VulkanExtensions() ([]string, error) {

	if (w == nil || w.ptr == nil) == false {

		var count C.uint
		if C.gk_vulkan_extensions(w.ptr, &count, nil) != 0 {
			return nil, fmt.Errorf("sdl2.Window.VulkanExtensions: SDL vulkan extensions failed: %s", C.GoString(C.gk_error()))
		} else if count == 0 {
			return nil, nil
		} else {

			names := make([]*C.char, int(count))
			if C.gk_vulkan_extensions(w.ptr, &count, (**C.char)(unsafe.Pointer(&names[0]))) == 0 {

				out := make([]string, 0, int(count))
				for _, name := range names[:int(count)] {
					out = append(out, C.GoString(name))
				}
				return out, nil

			} else {
				return nil, fmt.Errorf("sdl2.Window.VulkanExtensions: SDL vulkan extensions failed: %s", C.GoString(C.gk_error()))
			}

		}

	} else {
		return nil, fmt.Errorf("sdl2.Window.VulkanExtensions: Nil SDL window")
	}

}

func (w *Window) CreateVulkanSurface(instance uint64) (unsafe.Pointer, error) {

	if (w == nil || w.ptr == nil) == false {

		var surface unsafe.Pointer
		if C.gk_create_surface(w.ptr, C.uint64_t(instance), &surface) == 0 {
			return surface, nil
		} else {
			return nil, fmt.Errorf("sdl2.Window.CreateVulkanSurface: SDL vulkan surface failed: %s", C.GoString(C.gk_error()))
		}

	} else {
		return nil, fmt.Errorf("sdl2.Window.CreateVulkanSurface: Nil SDL window")
	}

}
