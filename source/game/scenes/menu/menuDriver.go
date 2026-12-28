package menu

import "gokeen/engine/renderers/vulkan"
import "errors"
import "time"

// menuDriver converts SDL input, discovery events, and blocking play sessions
// into runtime.Driver callbacks.
type menuDriver struct {
	session *menuSession
}

// Poll processes input and returns true when the menu should exit.
func (d *menuDriver) Poll() (bool, error) {

	s := d.session
	g := s.host
	st := s.state
	select {

	case <-g.Signals():
		return true, nil
	default:

	}

	// Pick up background LAN discovery results only while on the Join screen.
	if st.screen == screenJoin && st.discoverCh != nil {
		select {

		case res := <-st.discoverCh:
			st.sessions = res.sessions
			st.discovering = false
			st.discoverCh = nil
			if res.err != nil {
				st.status = "LAN search failed: " + res.err.Error()
			} else if len(res.sessions) == 0 {
				st.status = "No LAN games found. You can still enter an address."
			} else {
				st.status = ""
			}
		default:

		}
	}

	// A joined client may be started or dropped by the host while sitting in
	// the lobby.
	if st.screen == screenLobby && st.client != nil {

		if st.client.Disconnected() == true {

			st.resetToMain("Disconnected: "+st.client.DisconnectReason(), g)
			return false, nil

		}
		if st.client.Started() && st.client.SessionIndex() >= 0 {

			client := st.client
			s.title = nil
			_, quit, err := g.PlayArenaClient(client)
			client.Close()
			if err == nil {
				if quit == true {
					return true, nil
				} else {

					msg := g.TakeLastMenuMessage()
					st.resetToMain(msg, g)
					return false, nil

				}
			} else {
				return false, err
			}

		}

	}

	in, err := g.PollUIInput()
	if err == nil {

		s.scale = min(float32(max(in.Width, 1))/1000, float32(max(in.Height, 1))/750)
		in.MouseX /= s.scale
		in.MouseY /= s.scale
		in.ClickX /= s.scale
		in.ClickY /= s.scale
		in.Width = int(float32(in.Width)/s.scale + .5)
		in.Height = int(float32(in.Height)/s.scale + .5)
		s.input = in
		if in.Quit == false {

			w, h := float32(in.Width), float32(in.Height)
			action := st.handleInput(in, w, h, g)
			return s.handleAction(action, w, h)

		} else {
			return true, nil
		}

	} else {
		return false, err
	}

}

// Present submits the menu frame and recovers from stale swapchains.
func (d *menuDriver) Present() error {

	s := d.session
	if err := s.host.Renderer().Frame(); err != nil {

		if errors.Is(err, vulkan.ErrOutOfDate) == true {

			iw, ih := s.host.Window().Size()
			if resize_err := s.host.Renderer().Resize(iw, ih); resize_err != nil {
				return resize_err
			}

		} else {
			return err
		}

	}

	return nil

}

// Sleep paces the menu loop.
func (d *menuDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
