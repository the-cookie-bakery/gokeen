package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/engine/runtime"
import "gokeen/engine/ui"
import "gokeen/game/presentation"

// editorSession implements runtime.Scene, separating fixed editor camera
// updates from rendering.
type editorSession struct {
	ships    presentation.Fleet
	host     Host
	runtime  *runtime.Runtime
	ed       *editorState
	palette  []editorPaletteEntry
	batch    ui.Batch
	keys     map[int]bool
	mouse    map[int]bool
	uiMouseX float32
	uiMouseY float32
	next     string
	quit     bool
	playtest PlaytestSession
	playView bool
}

// Name identifies the editor scene.
func (s *editorSession) Name() string {
	return "editor"
}

// Enter captures the mouse for the fly camera.
func (s *editorSession) Enter(runtime_loop *runtime.Runtime) error {

	s.runtime = runtime_loop
	s.captureMouse()
	return nil

}

// Exit releases mouse capture when the editor closes.
func (s *editorSession) Exit() error {

	s.closePlaytest()
	s.releaseToMenu()
	return nil

}

// Step advances the editor camera on fixed simulation ticks.
func (s *editorSession) Step(dt float32) error {

	if s.playtest != nil {
		if err := s.playtest.Step(dt); err != nil {

			return err
		}
	}
	if s.ed.sceneDirty == true {
		if s.playtest != nil {

			if err := s.playtest.ApplyLevel(s.ed.level); err != nil {
				s.ed.status = "LIVE PATCH ERROR: " + err.Error()
			} else {
				s.ed.status = "LIVE PLAYTEST UPDATED"
			}
			s.ed.sceneDirty = false

		} else if ships, err := presentation.UploadLevelScene(s.host.Renderer(), s.host.Store(), s.ed.level); err != nil {
			return err
		} else {

			s.ships = ships
			s.ed.sceneDirty = false

		}
	}
	if s.ed.modal == editorModalNone && s.playView == false {

		s.ed.cam.update(dt, s.keys)
	}
	return nil

}

// Render builds the editor frame and submits UI vertices.
func (s *editorSession) Render(alpha float32, frame_dt float32) error {

	if s.playView == true && s.playtest != nil {

		if err := s.playtest.Render(alpha, frame_dt); err == nil {

			s.advanceFrame()
			return nil

		} else {
			return err
		}

	}
	w, h := s.host.Renderer().Extent()
	if (w <= 0 || h <= 0) == false {

		aspect := float32(w) / float32(h)
		view := maths.LookAtRH(s.ed.cam.position, s.ed.cam.position.Add(s.ed.cam.forward()), maths.V3(0, 1, 0))
		proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, 0.05, 400)
		vp := proj.Mul(view)
		s.host.Renderer().SetCamera(vp, s.ed.cam.position)
		s.host.Renderer().SetClipPlanes(0.05, 400)
		s.host.Renderer().SetScreenFX(vulkan.ScreenFX{})
		s.host.Renderer().SetFX(nil, nil)
		if s.playtest == nil {
			s.ships.Update(nil, frame_dt)
		}
		s.host.Renderer().SetBlood(nil)
		s.batch.Reset(float32(w), float32(h))
		s.ed.drawOverlay(&s.batch, float32(w), float32(h), vp, s.palette)
		if s.playtest != nil {
			s.batch.TextCentered(float32(w)*0.5, 12, 1.4, "LIVE PLAYTEST RUNNING - P RESUME VIEW / SHIFT+P STOP", ui.ColorGold)
		}
		switch s.ed.modal {

		case editorModalProperties, editorModalScripts, editorModalObjectives:
			s.ed.drawPropertiesModal(&s.batch, float32(w), float32(h), s.uiMouseX, s.uiMouseY)

		case editorModalPause:
			s.ed.drawPauseModal(&s.batch, float32(w), float32(h), s.uiMouseX, s.uiMouseY)

		}

		s.host.Renderer().SetUI(s.batch.Vertices)
		s.advanceFrame()
		return nil

	} else {
		return nil
	}

}

// advanceFrame handles the shell smoke-test frame limit.
func (s *editorSession) advanceFrame() {
	if s.host.AdvanceFrame() == true {

		s.closePlaytest()
		s.releaseToMenu()
		s.next = ""
		s.quit = true
		if s.runtime != nil {

			s.runtime.Stop()
		}

	}
}

// captureMouse captures relative mouse mode when a window is available.
func (s *editorSession) captureMouse() {
	if window := s.host.Window(); window != nil {

		window.CaptureMouse()
		window.SetCursorVisible(false)

	}
}

// setWindowTitle updates the editor/playtest title.
func (s *editorSession) setWindowTitle(title string) {
	if window := s.host.Window(); window != nil {
		window.SetTitle(title)
	}
}

// releaseToMenu restores the cursor and releases relative mouse mode.
func (s *editorSession) releaseToMenu() {
	if window := s.host.Window(); window != nil {

		window.ReleaseMouse()
		window.SetCursorVisible(true)

	}
}

// openModal opens a modal panel and releases mouse capture.
func (s *editorSession) openModal(modal editorModal) {

	s.ed.modal = modal
	s.ed.propError = ""
	if modal == editorModalProperties {

		s.ed.pauseSel = 0
	}

	s.releaseToMenu()
	if w, h := s.host.Renderer().Extent(); w > 0 && h > 0 {

		s.uiMouseX = float32(w) * 0.5
		s.uiMouseY = float32(h) * 0.5

	}

}

// closeModal closes the active modal and recaptures the mouse.
func (s *editorSession) closeModal() {

	s.ed.modal = editorModalNone
	s.ed.propError = ""
	s.captureMouse()
	s.keys = make(map[int]bool)
	s.mouse = make(map[int]bool)

}

// handleModal polls and applies one modal frame. It returns true when the
// editor should exit without an error.
func (s *editorSession) handleModal() (bool, error) {

	in, err := s.host.PollUIInput()
	if err == nil {

		if in.Quit == true {

			s.releaseToMenu()
			s.quit = true
			return true, nil

		}

		w, h := float32(in.Width), float32(in.Height)
		switch s.ed.modal {

		case editorModalPause:
			if in.pressed(keyEscape) == true {

				s.closeModal()
				break

			}

			if in.pressed(keyUp) == true {

				s.ed.pauseSel = (s.ed.pauseSel + 2) % 3
			}

			if in.pressed(keyDown) == true {

				s.ed.pauseSel = (s.ed.pauseSel + 1) % 3
			}

			activate := in.pressed(keyEnter)
			for i := 0; i < 3; i++ {

				rect := editorPauseButtonRect(w, h, i)
				if in.Clicked && rect.contains(in.ClickX, in.ClickY) {

					s.ed.pauseSel = i
					activate = true

				}

			}

			if activate == true {

				switch s.ed.pauseSel {

				case 0:
					s.closeModal()

				case 1:
					s.ed.save()
					if s.ed.dirty == false {

						s.closeModal()
					}

				case 2:
					s.releaseToMenu()
					s.next = ""
					s.quit = false
					return true, nil

				}
			}

		case editorModalProperties, editorModalScripts, editorModalObjectives:
			should_close, apply := s.ed.handlePropertiesUI(in, w, h)
			if apply == true {

				if err := s.ed.applyProperties(); err != nil {

					s.ed.propError = err.Error()
				} else {

					should_close = true
				}
			}

			if should_close == true {

				s.closeModal()
			}

		}

		return false, nil

	} else {
		return false, err
	}

}

// startOrTogglePlaytest starts a live playtest session or switches back to
// its running view.
func (s *editorSession) startOrTogglePlaytest() {

	if s.playtest != nil {

		s.playView = true
		s.playtest.SetEditing(false)
		s.setWindowTitle("GoKeen Editor Playtest")
		s.captureMouse()
		s.ed.status = "LIVE PLAYTEST VIEW - P RETURN TO EDIT"
		return

	}
	session, err := s.host.StartPlaytest(s.ed.level)
	if err != nil {

		s.ed.status = "PLAYTEST ERROR: " + err.Error()
		return

	}
	s.playtest = session
	s.playView = true
	s.playtest.SetEditing(false)
	s.setWindowTitle("GoKeen Editor Playtest")
	s.captureMouse()
	s.ed.status = "LIVE PLAYTEST RUNNING - P RETURN TO EDIT / SHIFT+P STOP"

}

// returnToEditorView keeps the live playtest running while showing the editor.
func (s *editorSession) returnToEditorView() {

	s.playView = false
	if s.playtest != nil {
		s.playtest.SetEditing(true)
	}
	s.setWindowTitle("GoKeen Editor")
	s.captureMouse()
	s.ed.status = "EDITING WITH LIVE PLAYTEST - P RESUME / SHIFT+P STOP"

}

// stopPlaytest closes the live playtest session.
func (s *editorSession) stopPlaytest() {

	s.closePlaytest()
	s.playView = false
	s.setWindowTitle("GoKeen Editor")
	s.captureMouse()
	s.ed.status = "LIVE PLAYTEST STOPPED"

}

// closePlaytest closes and clears the active live playtest.
func (s *editorSession) closePlaytest() {
	if s.playtest != nil {

		_ = s.playtest.Close()
		s.playtest = nil
		s.ships = nil
		s.ed.sceneDirty = true

	}
}
