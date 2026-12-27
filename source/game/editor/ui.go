package editor

import "gokeen/engine/ui"

const menuSentinel = "\x00menu"

const (
	keyEnter     = 13
	keyEscape    = 27
	keyBackspace = 8
	keyTab       = 9
	keyUp        = 1073741906
	keyDown      = 1073741905
	keyLeft      = 1073741904
	keyRight     = 1073741903
)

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

// Rect is a pixel-space UI rectangle.
type Rect struct {
	X, Y, W, H float32
}

// contains reports whether a point lies inside the rectangle.
func (r Rect) contains(x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// drawButton draws a standard editor button.
func drawButton(b *ui.Batch, r Rect, label string, hovered bool, scale float32) {
	fill := ui.RGBA(0.10, 0.14, 0.20, 0.95)
	border := ui.RGB(0.32, 0.38, 0.46)
	text := ui.ColorWhite
	if hovered == true {

		fill = ui.RGBA(0.16, 0.36, 0.40, 0.98)
		border = ui.ColorLine
		text = ui.ColorGold
	}

	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	tw := ui.TextWidth(label, scale)
	b.Text(r.X+(r.W-tw)*0.5, r.Y+(r.H-7*scale)*0.5, scale, label, text)
}

// drawPanel draws a standard editor panel background.
func drawPanel(b *ui.Batch, x, y, w, h float32) {
	b.Rect(x, y, w, h, ui.ColorPanel)
	b.Outline(x, y, w, h, 2, ui.RGB(0.22, 0.34, 0.42))
}
