package editor

import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "errors"
import "time"

// editorDriver adapts SDL events and Vulkan presentation to runtime.Driver.
type editorDriver struct {
	session *editorSession
}

// Poll processes OS input and modal UI before the runtime steps the scene.
func (d *editorDriver) Poll() (bool, error) {

	s := d.session
	select {

	case <-s.host.Signals():
		s.releaseToMenu()
		s.quit = true
		return true, nil
	default:

	}

	if s.playView == true && s.playtest != nil {

		event, err := s.playtest.Poll()
		if err == nil {

			if event.ToggleEdit == true {

				s.returnToEditorView()
			}

			if event.Stop == true {

				s.stopPlaytest()
				if event.Message != "" {

					s.ed.status = event.Message
				}

			}

			return false, nil

		} else {
			return false, err
		}

	}

	if s.ed.modal != editorModalNone {

		stop, err := s.handleModal()
		if err == nil {
			return stop, nil
		} else {
			return false, err
		}

	}

	action := editorKeyNone
	for {

		event, ok := s.host.Window().Poll()
		if ok == false {

			break
		}

		switch event.Type {

		case sdl2.EventQuit:
			s.releaseToMenu()
			s.quit = true
			return true, nil

		case sdl2.EventKey:
			s.keys[event.Key] = event.Action != 0
			if event.Action == 1 {

				act := s.ed.handleKey(event.Key, s.keys, s.palette, s.openModal)
				if act != editorKeyNone {

					action = act
				}

			}

		case sdl2.EventMouseButton:
			s.mouse[event.Button] = event.Action != 0
			if event.Action == 1 && event.Button == 1 {
				if s.ed.palette >= 0 && s.ed.palette < len(s.palette) {

					s.ed.placeFromPalette(s.palette[s.ed.palette])
				}
			}

		case sdl2.EventMouseMove:
			s.ed.cam.yaw += float32(event.MouseDX) * 0.0022 * s.host.MouseSensitivity()
			s.ed.cam.pitch -= float32(event.MouseDY) * 0.0022 * s.host.MouseSensitivity()
			s.ed.cam.pitch = clamp(s.ed.cam.pitch, -1.5, 1.5)

		case sdl2.EventMouseWheel:
			shift := s.keys[1073742049] || s.keys[1073742053]
			if shift == true {

				steps := int(event.MouseDY)
				if steps == 0 {

					break
				}

				dir := 1
				if steps > 0 {

					dir = -1
				}

				for i := 0; i < absInt(steps); i++ {

					s.ed.cyclePalette(dir, s.palette)
				}

			} else {

				s.ed.placeDist += float32(event.MouseDY)
				s.ed.placeDist = clamp(s.ed.placeDist, 1, 128)

			}

		case sdl2.EventResize:
			if event.Width > 0 && event.Height > 0 {

				if err := s.host.Renderer().Resize(event.Width, event.Height); err != nil {

					return false, err
				}
			}

		}

	}

	if action == editorKeyPause {

		s.openModal(editorModalPause)
	} else if action == editorKeyPlaytest {
		s.startOrTogglePlaytest()
	} else if action == editorKeyPlaytestStop {
		s.stopPlaytest()
	}

	return false, nil

}

// Present submits the Vulkan frame and recovers from stale swapchains.
func (d *editorDriver) Present() error {

	s := d.session
	if err := s.host.Renderer().Frame(); err != nil {

		if errors.Is(err, vulkan.ErrOutOfDate) == true {

			w, h := s.host.Window().Size()
			return s.host.Renderer().Resize(w, h)

		} else {
			return err
		}

	}

	return nil

}

// Sleep paces the loop.
func (d *editorDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
