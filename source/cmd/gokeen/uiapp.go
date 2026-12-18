package main

import (
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/ui"
)

// menuSentinel is returned by gameplay loops when the player leaves a session
// back to the main menu.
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

type uiInput struct {
	MouseX, MouseY float32
	ClickX, ClickY float32
	Clicked        bool
	MouseMoved     bool
	Keys           []int
	Text           string
	Quit           bool
	Width, Height  int
}

func (in uiInput) pressed(key int) bool {
	for _, k := range in.Keys {
		if k == key {
			return true
		}
	}
	return false
}

func (in uiInput) center() (float32, float32) {
	return float32(in.Width) * 0.5, float32(in.Height) * 0.5
}

type uiRect struct {
	X, Y, W, H float32
}

func (r uiRect) contains(x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// pollUIInput consumes SDL events for a menu or overlay frame. Cursor
// visibility and mouse capture are controlled by the caller.
func (g *gameRuntime) pollUIInput() (uiInput, error) {
	w, h := g.renderer.Extent()
	in := uiInput{MouseX: g.uiMouseX, MouseY: g.uiMouseY, Width: w, Height: h}
	for {
		ev, ok := g.window.Poll()
		if !ok {
			break
		}
		switch ev.Type {
		case sdl2.EventQuit:
			in.Quit = true
		case sdl2.EventKey:
			if ev.Action == 1 {
				in.Keys = append(in.Keys, ev.Key)
			}
		case sdl2.EventText:
			in.Text += ev.Text
		case sdl2.EventMouseMove:
			g.uiMouseX = float32(ev.MouseX)
			g.uiMouseY = float32(ev.MouseY)
			in.MouseMoved = true
		case sdl2.EventMouseButton:
			g.uiMouseX = float32(ev.MouseX)
			g.uiMouseY = float32(ev.MouseY)
			if ev.Button == 1 && ev.Action == 1 {
				in.Clicked = true
				in.ClickX = g.uiMouseX
				in.ClickY = g.uiMouseY
			}
		case sdl2.EventResize:
			if ev.Width > 0 && ev.Height > 0 {
				if err := g.renderer.Resize(ev.Width, ev.Height); err != nil {
					return in, err
				}
				in.Width, in.Height = ev.Width, ev.Height
			}
		}
	}
	in.MouseX, in.MouseY = g.uiMouseX, g.uiMouseY
	return in, nil
}

func drawButton(b *ui.Batch, r uiRect, label string, hovered bool, scale float32) {
	fill := ui.RGBA(0.10, 0.14, 0.20, 0.95)
	border := ui.RGB(0.32, 0.38, 0.46)
	text := ui.ColorWhite
	if hovered {
		fill = ui.RGBA(0.16, 0.36, 0.40, 0.98)
		border = ui.ColorLine
		text = ui.ColorGold
	}
	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	tw := ui.TextWidth(label, scale)
	b.Text(r.X+(r.W-tw)*0.5, r.Y+(r.H-7*scale)*0.5, scale, label, text)
}

func drawPanel(b *ui.Batch, x, y, w, h float32) {
	b.Rect(x, y, w, h, ui.ColorPanel)
	b.Outline(x, y, w, h, 2, ui.RGB(0.22, 0.34, 0.42))
}

func drawTextField(b *ui.Batch, r uiRect, label, value string, active bool, scale float32) {
	border := ui.RGB(0.30, 0.36, 0.44)
	labelColor := ui.ColorDim
	valueColor := ui.ColorWhite
	if active {
		border = ui.ColorLine
		labelColor = ui.ColorGold
		valueColor = ui.ColorWhite
	}
	b.Rect(r.X, r.Y, r.W, r.H, ui.RGBA(0.02, 0.035, 0.055, 0.96))
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	b.Text(r.X+12, r.Y-runeLineHeight(scale)*0.5-4, scale*0.8, label, labelColor)
	shown := value
	if active {
		shown += "_"
	}
	b.Text(r.X+12, r.Y+(r.H-7*scale)*0.5, scale, shown, valueColor)
}

func runeLineHeight(scale float32) float32 {
	return 7 * scale
}
