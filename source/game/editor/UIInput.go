package editor

// UIInput is one polled menu/editor input frame.
type UIInput struct {
	MouseX, MouseY float32
	ClickX, ClickY float32
	Clicked        bool
	MouseMoved     bool
	Keys           []int
	Text           string
	Quit           bool
	Width, Height  int
}

// pressed reports whether key was pressed in this frame.
func (in UIInput) pressed(key int) bool {

	for _, candidate := range in.Keys {
		if candidate == key {

			return true
		}
	}

	return false

}
