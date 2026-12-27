//go:build linux

package sdl2

type Event struct {
	Type    EventType
	Key     int
	Scan    int
	Action  int
	Mod     int
	MouseX  int
	MouseY  int
	MouseDX int
	MouseDY int
	Button  int
	Width   int
	Height  int
	Text    string
}
