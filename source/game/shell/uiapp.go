package shell

import (
	"gokeen/engine/platforms/sdl2"
	gameui "gokeen/game/presentation/ui"
)

// pollUIInput consumes SDL events for a menu or overlay frame.
func (g *gameRuntime) pollUIInput() (gameui.Input, error) {
	w, h := g.renderer.Extent()
	in := gameui.Input{MouseX: g.uiMouseX, MouseY: g.uiMouseY, Width: w, Height: h}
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

func (g *gameRuntime) PollUIInput() (gameui.Input, error) {
	return g.pollUIInput()
}
