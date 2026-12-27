package arena

import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import gameui "gokeen/game/presentation/ui"
import "errors"
import "time"

// arenaDriver adapts SDL input and Vulkan presentation to runtime.Driver.
type arenaDriver struct {
	session *arenaLevelSession
}

// Poll processes pause/UI or gameplay SDL input before the runtime steps.
func (d *arenaDriver) Poll() (bool, error) {

	s := d.session
	g := s.host
	select {

	case <-g.Signals():
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
		s.quit = true
		return true, nil
	default:

	}
	if s.paused == false {

		for {

			event, ok := g.Window().Poll()
			if ok == false {
				break
			}
			switch event.Type {

			case sdl2.EventQuit:
				g.Window().ReleaseMouse()
				g.Window().SetCursorVisible(true)
				s.quit = true
				return true, nil

			case sdl2.EventKey:
				s.keys[event.Key] = event.Action != 0
				if event.Action == 1 && event.Key == int('p') {
					s.toggle_requested = true
				}
				if event.Action == 1 && event.Key == int('v') {
					if s.camera.Controller.Toggle(0.35) == true {
						s.syncLocalCameraVisibility()
					}
				}
				if event.Action == 1 && event.Key == gameui.KeyEscape {

					s.paused = true
					s.pauseSelection = 0
					g.Window().ReleaseMouse()
					g.Window().SetCursorVisible(true)
					g.SetUIMouse(0, 0)

				}

			case sdl2.EventMouseButton:
				s.mouse[event.Button] = event.Action != 0

			case sdl2.EventMouseMove:
				s.hud.ViewYaw += float32(event.MouseDX) * 0.0022 * g.Settings().MouseSensitivity
				s.hud.ViewPitch -= float32(event.MouseDY) * 0.0022 * g.Settings().MouseSensitivity
				s.hud.ViewPitch = clamp(s.hud.ViewPitch, -1.45, 1.45)

			case sdl2.EventResize:
				if event.Width > 0 && event.Height > 0 {
					if err := g.Renderer().Resize(event.Width, event.Height); err != nil {
						return false, err
					}
				}

			}

		}
		return false, nil

	} else {
		return d.pollPaused()
	}

}

// pollPaused handles mouse/keys for the pause overlay.
func (d *arenaDriver) pollPaused() (bool, error) {

	s := d.session
	g := s.host
	in, err := g.PollUIInput()
	if err == nil {

		s.pauseInput = in
		if in.Quit == true {

			g.Window().ReleaseMouse()
			g.Window().SetCursorVisible(true)
			s.quit = true
			return true, nil

		}
		pw, ph := float32(in.Width), float32(in.Height)
		for i := 0; i < 2; i++ {
			if pauseButtonRect(pw, ph, i).Contains(in.MouseX, in.MouseY) == true {
				s.pauseSelection = i
			}
		}
		if in.Pressed(gameui.KeyUp) || in.Pressed(gameui.KeyDown) {
			s.pauseSelection = (s.pauseSelection + 1) % 2
		}
		activate := in.Pressed(gameui.KeyEnter)
		for i := 0; i < 2; i++ {
			if in.Clicked && pauseButtonRect(pw, ph, i).Contains(in.ClickX, in.ClickY) {

				s.pauseSelection = i
				activate = true

			}
		}
		if in.Pressed(gameui.KeyEscape) == true {

			s.paused = false
			g.Window().CaptureMouse()
			s.keys = make(map[int]bool)
			s.mouse = make(map[int]bool)
			return false, nil

		}
		if activate == true {

			if s.pauseSelection == 0 {

				s.paused = false
				g.Window().CaptureMouse()
				s.keys = make(map[int]bool)
				s.mouse = make(map[int]bool)
				return false, nil

			}
			g.Window().ReleaseMouse()
			g.Window().SetCursorVisible(true)
			if g.InPlaytest() || g.MenuMode() {

				s.next = MenuSentinel
				s.quit = false

			} else {

				s.next = ""
				s.quit = true

			}
			return true, nil

		}
		return false, nil

	} else {
		return false, err
	}

}

// Present submits the Vulkan frame and recovers from stale swapchains.
func (d *arenaDriver) Present() error {

	g := d.session.host
	if err := g.Renderer().Frame(); err != nil {

		if errors.Is(err, vulkan.ErrOutOfDate) == true {

			iw, ih := g.Window().Size()
			return g.Renderer().Resize(iw, ih)

		} else {
			return err
		}

	}
	return nil

}

// Sleep paces the arena loop.
func (d *arenaDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
