// Package ui holds presentation-layer immediate-mode input and drawing helpers
// shared by the menu and gameplay scenes without depending on shell globals.

package ui

// Input is one polled frame of UI input.
type Input struct {
	MouseX, MouseY float32
	ClickX, ClickY float32
	Clicked        bool
	MouseMoved     bool
	Keys           []int
	Text           string
	Quit           bool
	Width, Height  int
}

// Pressed reports whether key was newly pressed during this input frame.
func (in Input) Pressed(key int) bool {

	for _, k := range in.Keys {

		if k == key {

			return true
		}
	}

	return false

}

// Center returns the input viewport center.
func (in Input) Center() (float32, float32) {
	return float32(in.Width) * 0.5, float32(in.Height) * 0.5
}

const (
	KeyEnter     = 13
	KeyEscape    = 27
	KeyBackspace = 8
	KeyTab       = 9
	KeyUp        = 1073741906
	KeyDown      = 1073741905
	KeyLeft      = 1073741904
	KeyRight     = 1073741903
)
