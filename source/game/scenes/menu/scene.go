package menu

import "errors"
import gamehud "gokeen/game/presentation/hud"
import "strings"
import "time"

import "gokeen/engine/renderers/vulkan"
import "gokeen/engine/runtime"
import "gokeen/engine/ui"
import gameui "gokeen/game/presentation/ui"
import "gokeen/levels"

// menuSession implements runtime.Scene for the immediate-mode main menu.
type menuSession struct {
	host  Host
	state *menuState
	batch ui.Batch
	input gameui.Input
}

// Name identifies the menu scene.
func (s *menuSession) Name() string {
	return "menu"
}

// Enter prepares the menu scene.
func (s *menuSession) Enter(runtime_loop *runtime.Runtime) error {
	_ = runtime_loop
	return nil
}

// Exit releases network and cursor resources.
func (s *menuSession) Exit() error {
	s.state.cleanup()
	s.host.Window().ReleaseMouse()
	s.host.Window().RestoreCursor()
	return nil
}

// Step performs no fixed simulation; menu state advances in Poll.
func (s *menuSession) Step(dt float32) error {
	_ = dt
	return nil
}

// Render draws the active menu screen into the UI batch.
func (s *menuSession) Render(alpha float32, frame_dt float32) error {
	_ = alpha
	_ = frame_dt
	w, h := float32(s.input.Width), float32(s.input.Height)
	s.batch.Reset(w, h)
	gamehud.DrawMenuBackdrop(&s.batch, w, h)
	switch s.state.screen {
	case screenMain:
		s.state.drawMain(&s.batch, w, h, s.input)
	case screenHostSetup:
		s.state.drawHostSetup(&s.batch, w, h, s.input)
	case screenJoin:
		s.state.drawJoin(&s.batch, w, h, s.input)
	case screenLobby:
		s.state.drawLobby(&s.batch, w, h, s.input)
	case screenOptions:
		s.state.drawOptions(&s.batch, w, h, s.input, s.host)
	case screenLevels:
		s.state.drawLevels(&s.batch, w, h, s.input)
	case screenLevelForm:
		s.state.drawLevelForm(&s.batch, w, h, s.input, s.host)
	}

	s.host.Renderer().SetUI(s.batch.Vertices)
	return nil
}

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
		if st.client.Disconnected() {
			st.resetToMain("Disconnected: "+st.client.DisconnectReason(), g)
			return false, nil
		}
		if st.client.Started() && st.client.SessionIndex() >= 0 {
			client := st.client
			_, quit, err := g.PlayArenaClient(client)
			client.Close()
			if err != nil {
				return false, err
			}
			if quit {
				return true, nil
			}
			msg := g.TakeLastMenuMessage()
			st.resetToMain(msg, g)
			return false, nil
		}
	}

	in, err := g.PollUIInput()
	if err != nil {
		return false, err
	}
	s.input = in
	if in.Quit {
		return true, nil
	}

	w, h := float32(in.Width), float32(in.Height)
	action := st.handleInput(in, w, h, g)
	return s.handleAction(action, w, h)
}

// handleAction executes one menu action. Blocking play sessions return to the
// menu before the next frame is rendered.
func (s *menuSession) handleAction(action menuAction, w, h float32) (bool, error) {
	g := s.host
	st := s.state
	_ = w
	_ = h
	switch action {
	case actQuit:
		g.PlayUISound("shared/audio/audio/ui_back", 0.45)
		return true, nil
	case actOpenHostSetup:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		st.screen = screenHostSetup
		st.hostActive = 0
		st.status = ""
	case actOpenJoin:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		st.screen = screenJoin
		st.joinActive = 1
		st.status = ""
		st.startDiscovery()
	case actOpenOptions:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		st.screen = screenOptions
		st.optionsSel = 0
		st.status = ""
	case actOpenLevels:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		st.screen = screenLevels
		st.levelStatus = ""
		st.refreshLevels(g)
	case actPlayLevel:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		quit, err := st.playSelectedLevel(g)
		if err != nil {
			st.levelStatus = err.Error()
			break
		}
		if quit {
			return true, nil
		}
		st.screen = screenLevels
		st.refreshLevels(g)
		if msg := g.TakeLastMenuMessage(); msg != "" {
			st.levelStatus = msg
		}
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
	case actEditLevel:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		sel, ok := st.selectedLevel()
		if ok == false {
			st.levelStatus = "NO LEVEL SELECTED"
			break
		}
		quit, err := g.EditLevel(sel.ID)
		if err != nil {
			st.levelStatus = err.Error()
			g.PlayUISound("shared/audio/audio/ui_back", 0.4)
			break
		}
		if quit {
			return true, nil
		}
		st.screen = screenLevels
		st.refreshLevels(g)
		st.levelStatus = "EDITOR CLOSED"
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
	case actOpenLevelNew:
		st.openLevelForm(0, "", g)
	case actOpenLevelDuplicate:
		sel, ok := st.selectedLevel()
		if ok == false {
			st.levelStatus = "NO LEVEL SELECTED"
			break
		}
		st.openLevelForm(1, string(sel.ID)+"_copy", g)
	case actOpenLevelRename:
		sel, ok := st.selectedLevel()
		if ok == false {
			st.levelStatus = "NO LEVEL SELECTED"
			break
		}
		st.openLevelForm(2, string(sel.ID), g)
	case actDeleteLevel:
		sel, ok := st.selectedLevel()
		if ok == false {
			st.levelStatus = "NO LEVEL SELECTED"
			break
		}
		if err := g.Library().Delete(sel.ID); err != nil {
			st.levelStatus = err.Error()
		} else {
			st.levelStatus = "DELETED " + string(sel.ID)
			st.refreshLevels(g)
		}
	case actLevelFormSubmit:
		if err := st.submitLevelForm(g); err != nil {
			st.levelStatus = err.Error()
			g.PlayUISound("shared/audio/audio/ui_back", 0.35)
		} else {
			g.PlayUISound("shared/audio/audio/ui_lobby_join", 0.4)
			st.screen = screenLevels
			st.refreshLevels(g)
		}
	case actLevelFormCancel:
		g.PlayUISound("shared/audio/audio/ui_back", 0.4)
		st.screen = screenLevels
		st.levelStatus = ""
	case actRefreshLAN:
		g.PlayUISound("shared/audio/audio/ui_click", 0.45)
		st.startDiscovery()
	case actHostBegin:
		if err := st.beginHost(g); err != nil {
			g.PlayUISound("shared/audio/audio/ui_back", 0.4)
			st.status = err.Error()
		} else {
			g.PlayUISound("shared/audio/audio/ui_lobby_join", 0.5)
			st.screen = screenLobby
			st.lobbyHost = true
			st.lobbySel = 0
			st.status = ""
		}
	case actJoinConnect:
		if err := st.beginJoin(); err != nil {
			g.PlayUISound("shared/audio/audio/ui_back", 0.4)
			st.status = err.Error()
		} else {
			g.PlayUISound("shared/audio/audio/ui_lobby_join", 0.5)
			st.screen = screenLobby
			st.lobbyHost = false
			st.lobbySel = 0
			st.status = ""
		}
	case actLeaveLobby:
		g.PlayUISound("shared/audio/audio/ui_lobby_leave", 0.5)
		st.resetToMain("", g)
	case actStartHostGame:
		if st.host == nil {
			break
		}
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		level_id := strings.TrimSpace(st.hostLevel)
		if level_id == "" {
			level_id = "arena"
		}
		_, raw_level, load_err := g.Library().Load(levels.LevelID(level_id))
		if load_err != nil {
			st.status = load_err.Error()
			break
		}
		players, start_err := st.host.StartGameLevel(level_id, raw_level)
		if start_err != nil {
			st.status = start_err.Error()
			break
		}
		host := st.host
		_, quit, play_err := g.PlayArenaHost(levels.LevelID(level_id), host, players)
		host.Close()
		if play_err != nil {
			return false, play_err
		}
		if quit {
			return true, nil
		}
		msg := g.TakeLastMenuMessage()
		st.resetToMain(msg, g)
	case actSolo:
		g.PlayUISound("shared/audio/audio/ui_click", 0.5)
		_, quit, play_err := g.PlayArena("arena")
		if play_err != nil {
			return false, play_err
		}
		if quit {
			return true, nil
		}
		msg := g.TakeLastMenuMessage()
		st.resetToMain(msg, g)
	}

	return false, nil
}

// Present submits the menu frame and recovers from stale swapchains.
func (d *menuDriver) Present() error {
	s := d.session
	if err := s.host.Renderer().Frame(); err != nil {
		if errors.Is(err, vulkan.ErrOutOfDate) == false {
			return err
		}
		iw, ih := s.host.Window().Size()
		if resize_err := s.host.Renderer().Resize(iw, ih); resize_err != nil {
			return resize_err
		}
	}

	return nil
}

// Sleep paces the menu loop.
func (d *menuDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
