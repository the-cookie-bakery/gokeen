package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"gokeen/assets"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/ui"
	"gokeen/gameplay/netplay"
	"gokeen/levels"
)

type menuScreen int

const (
	screenMain menuScreen = iota
	screenHostSetup
	screenJoin
	screenLobby
	screenOptions
	screenLevels
	screenLevelForm
)

type menuAction int

const (
	actNone menuAction = iota
	actQuit
	actSolo
	actOpenHostSetup
	actOpenJoin
	actHostBegin
	actJoinConnect
	actRefreshLAN
	actStartHostGame
	actLeaveLobby
	actStartClientGame
	actOpenOptions
	actOpenLevels
	actPlayLevel
	actEditLevel
	actOpenLevelNew
	actOpenLevelDuplicate
	actOpenLevelRename
	actDeleteLevel
	actLevelFormSubmit
	actLevelFormCancel
)

type discoveryResult struct {
	sessions []netplay.DiscoveryInfo
	err      error
}

type menuState struct {
	screen     menuScreen
	mainSel    int
	hostActive int
	joinActive int
	status     string

	hostName   string
	serverName string
	portText   string
	maxText    string
	yorpText   string
	gargText   string
	scoreText  string
	hostLevel  string

	levels          []levels.Summary
	levelSel        int
	levelScroll     int
	levelStatus     string
	levelFormMode   int // 0 new, 1 duplicate, 2 rename
	levelName       string
	levelStyle      int
	levelFormActive int

	joinName string
	joinAddr string

	sessions       []netplay.DiscoveryInfo
	discoverCh     chan discoveryResult
	discoverCancel context.CancelFunc
	discovering    bool

	host       *netplay.Host
	client     *netplay.Client
	lobbyHost  bool
	lobbySel   int
	optionsSel int
}

func defaultPlayerName() string {
	if v := strings.TrimSpace(os.Getenv("USER")); v != "" {
		return v
	}
	return "Player"
}

func newMenuState() *menuState {
	name := defaultPlayerName()
	return &menuState{
		screen:     screenMain,
		hostName:   name,
		serverName: "Keen Arena",
		portText:   strconv.Itoa(netplay.DefaultPort),
		maxText:    "4",
		yorpText:   "8",
		gargText:   "2",
		scoreText:  "30",
		hostLevel:  "arena",
		joinName:   name,
	}
}

func (st *menuState) cleanup() {
	if st.discoverCancel != nil {
		st.discoverCancel()
		st.discoverCancel = nil
	}
	if st.host != nil {
		st.host.Close()
		st.host = nil
	}
	if st.client != nil {
		st.client.Close()
		st.client = nil
	}
}

func (st *menuState) resetToMain(status string, g *gameRuntime) {
	st.cleanup()
	playerName := st.hostName
	if playerName == "" {
		playerName = defaultPlayerName()
	}
	ns := newMenuState()
	ns.joinName = playerName
	ns.status = status
	*st = *ns
	g.window.SetTitle("GoKeen")
	g.window.ReleaseMouse()
	g.window.SetCursorVisible(true)
}

// runMenu is the main menu/lobby loop. Solo and LAN game sessions run inside
// it and return here when the player leaves or the session ends.
func (g *gameRuntime) runMenu() error {
	g.window.ReleaseMouse()
	g.window.SetCursorVisible(true)
	g.window.SetTitle("GoKeen")
	st := newMenuState()
	batch := ui.Batch{}
	for {
		start := time.Now()
		select {
		case <-g.signals:
			st.cleanup()
			g.window.ReleaseMouse()
			g.window.RestoreCursor()
			return nil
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
		// A joined client may be started or dropped by the host while sitting
		// in the lobby.
		if st.screen == screenLobby && st.client != nil {
			if st.client.Disconnected() {
				st.resetToMain("Disconnected: "+st.client.DisconnectReason(), g)
				continue
			}
			if st.client.Started() && st.client.SessionIndex() >= 0 {
				client := st.client
				next, quit, err := g.playArenaClient(client)
				client.Close()
				if err != nil {
					st.cleanup()
					return err
				}
				if quit {
					st.cleanup()
					return nil
				}
				_ = next
				msg := g.lastMenuMessage
				g.lastMenuMessage = ""
				st.resetToMain(msg, g)
				continue
			}
		}

		in, err := g.pollUIInput()
		if err != nil {
			st.cleanup()
			return err
		}
		if in.Quit {
			st.cleanup()
			return nil
		}
		w, h := float32(in.Width), float32(in.Height)
		action := st.handleInput(in, w, h, g)
		switch action {
		case actQuit:
			g.playUISound("shared/audio/audio/ui_back", 0.45)
			st.cleanup()
			return nil
		case actOpenHostSetup:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			st.screen = screenHostSetup
			st.hostActive = 0
			st.status = ""
		case actOpenJoin:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			st.screen = screenJoin
			st.joinActive = 1
			st.status = ""
			st.startDiscovery()
		case actOpenOptions:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			st.screen = screenOptions
			st.optionsSel = 0
			st.status = ""
		case actOpenLevels:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			st.screen = screenLevels
			st.levelStatus = ""
			st.refreshLevels(g)
		case actPlayLevel:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			quit, err := st.playSelectedLevel(g)
			if err != nil {
				st.levelStatus = err.Error()
				break
			}
			if quit {
				st.cleanup()
				return nil
			}
			st.screen = screenLevels
			st.refreshLevels(g)
			if g.lastMenuMessage != "" {
				st.levelStatus = g.lastMenuMessage
				g.lastMenuMessage = ""
			}
			g.window.ReleaseMouse()
			g.window.SetCursorVisible(true)
		case actEditLevel:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			sel, ok := st.selectedLevel()
			if !ok {
				st.levelStatus = "NO LEVEL SELECTED"
				break
			}
			_, quit, err := g.editLevel(sel.ID)
			if err != nil {
				st.levelStatus = err.Error()
				g.playUISound("shared/audio/audio/ui_back", 0.4)
				break
			}
			if quit {
				st.cleanup()
				return nil
			}
			st.screen = screenLevels
			st.refreshLevels(g)
			st.levelStatus = "EDITOR CLOSED"
			g.window.ReleaseMouse()
			g.window.SetCursorVisible(true)
		case actOpenLevelNew:
			st.openLevelForm(0, "", g)
		case actOpenLevelDuplicate:
			sel, ok := st.selectedLevel()
			if !ok {
				st.levelStatus = "NO LEVEL SELECTED"
				break
			}
			st.openLevelForm(1, string(sel.ID)+"_copy", g)
		case actOpenLevelRename:
			sel, ok := st.selectedLevel()
			if !ok {
				st.levelStatus = "NO LEVEL SELECTED"
				break
			}
			st.openLevelForm(2, string(sel.ID), g)
		case actDeleteLevel:
			sel, ok := st.selectedLevel()
			if !ok {
				st.levelStatus = "NO LEVEL SELECTED"
				break
			}
			if err := g.library.Delete(sel.ID); err != nil {
				st.levelStatus = err.Error()
			} else {
				st.levelStatus = "DELETED " + string(sel.ID)
				st.refreshLevels(g)
			}
		case actLevelFormSubmit:
			if err := st.submitLevelForm(g); err != nil {
				st.levelStatus = err.Error()
				g.playUISound("shared/audio/audio/ui_back", 0.35)
			} else {
				g.playUISound("shared/audio/audio/ui_lobby_join", 0.4)
				st.screen = screenLevels
				st.refreshLevels(g)
			}
		case actLevelFormCancel:
			g.playUISound("shared/audio/audio/ui_back", 0.4)
			st.screen = screenLevels
			st.levelStatus = ""
		case actRefreshLAN:
			g.playUISound("shared/audio/audio/ui_click", 0.45)
			st.startDiscovery()
		case actHostBegin:
			if err := st.beginHost(g); err != nil {
				g.playUISound("shared/audio/audio/ui_back", 0.4)
				st.status = err.Error()
			} else {
				g.playUISound("shared/audio/audio/ui_lobby_join", 0.5)
				st.screen = screenLobby
				st.lobbyHost = true
				st.lobbySel = 0
				st.status = ""
			}
		case actJoinConnect:
			if err := st.beginJoin(); err != nil {
				g.playUISound("shared/audio/audio/ui_back", 0.4)
				st.status = err.Error()
			} else {
				g.playUISound("shared/audio/audio/ui_lobby_join", 0.5)
				st.screen = screenLobby
				st.lobbyHost = false
				st.lobbySel = 0
				st.status = ""
			}
		case actLeaveLobby:
			g.playUISound("shared/audio/audio/ui_lobby_leave", 0.5)
			st.resetToMain("", g)
		case actStartHostGame:
			if st.host == nil {
				break
			}
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			levelID := strings.TrimSpace(st.hostLevel)
			if levelID == "" {
				levelID = "arena"
			}
			_, rawLevel, lerr := g.library.Load(levels.LevelID(levelID))
			if lerr != nil {
				st.status = lerr.Error()
				break
			}
			players, err := st.host.StartGameLevel(levelID, rawLevel)
			if err != nil {
				st.status = err.Error()
				break
			}
			host := st.host
			next, quit, err := g.playArenaHost(levels.LevelID(levelID), host, players)
			host.Close()
			_ = next
			if err != nil {
				st.cleanup()
				return err
			}
			if quit {
				st.cleanup()
				return nil
			}
			msg := g.lastMenuMessage
			g.lastMenuMessage = ""
			st.resetToMain(msg, g)
			continue
		case actSolo:
			g.playUISound("shared/audio/audio/ui_click", 0.5)
			next, quit, err := g.playArena("arena")
			_ = next
			if err != nil {
				st.cleanup()
				return err
			}
			if quit {
				st.cleanup()
				return nil
			}
			msg := g.lastMenuMessage
			g.lastMenuMessage = ""
			st.resetToMain(msg, g)
			continue
		}

		// Draw the active screen.
		batch.Reset(w, h)
		drawMenuBackdrop(&batch, w, h)
		switch st.screen {
		case screenMain:
			st.drawMain(&batch, w, h, in)
		case screenHostSetup:
			st.drawHostSetup(&batch, w, h, in)
		case screenJoin:
			st.drawJoin(&batch, w, h, in)
		case screenLobby:
			st.drawLobby(&batch, w, h, in)
		case screenOptions:
			st.drawOptions(&batch, w, h, in, g)
		case screenLevels:
			st.drawLevels(&batch, w, h, in)
		case screenLevelForm:
			st.drawLevelForm(&batch, w, h, in, g)
		}
		g.renderer.SetUI(batch.Vertices)
		if err := g.renderer.Frame(); err != nil {
			if !errors.Is(err, vulkan.ErrOutOfDate) {
				st.cleanup()
				return err
			}
			iw, ih := g.window.Size()
			if err := g.renderer.Resize(iw, ih); err != nil {
				st.cleanup()
				return err
			}
		}
		if elapsed := time.Since(start); elapsed < 8*time.Millisecond {
			time.Sleep(8*time.Millisecond - elapsed)
		}
	}
}

func (st *menuState) startDiscovery() {
	if st.discoverCancel != nil {
		st.discoverCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1600*time.Millisecond)
	st.discoverCancel = cancel
	ch := make(chan discoveryResult, 1)
	st.discoverCh = ch
	st.discovering = true
	st.sessions = nil
	go func() {
		sessions, err := netplay.Discover(ctx, 900*time.Millisecond)
		ch <- discoveryResult{sessions: sessions, err: err}
	}()
}

func (st *menuState) beginHost(g *gameRuntime) error {
	port, err := strconv.Atoi(strings.TrimSpace(st.portText))
	if err != nil || port < 1 || port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	maxPlayers, err := strconv.Atoi(strings.TrimSpace(st.maxText))
	if err != nil || maxPlayers < 1 || maxPlayers > netplay.MaxPlayersLimit {
		return fmt.Errorf("max humans must be between 1 and %d", netplay.MaxPlayersLimit)
	}
	yorps, err := strconv.Atoi(strings.TrimSpace(st.yorpText))
	if err != nil || yorps < 0 || yorps > 32 {
		return errors.New("Yorp bots must be between 0 and 32")
	}
	gargs, err := strconv.Atoi(strings.TrimSpace(st.gargText))
	if err != nil || gargs < 0 || gargs > 16 {
		return errors.New("Garg bots must be between 0 and 16")
	}
	score, err := strconv.Atoi(strings.TrimSpace(st.scoreText))
	if err != nil || score < 0 {
		return errors.New("score limit must be 0 (endless) or positive")
	}
	name := strings.TrimSpace(st.hostName)
	if name == "" {
		name = "Host"
	}
	serverName := strings.TrimSpace(st.serverName)
	if serverName == "" {
		serverName = name + "'s Arena"
	}
	levelID := strings.TrimSpace(st.hostLevel)
	if levelID == "" {
		levelID = "arena"
	}
	if g != nil && g.library != nil {
		if _, _, lerr := g.library.Load(levels.LevelID(levelID)); lerr != nil {
			return fmt.Errorf("level %q: %w", levelID, lerr)
		}
	}
	st.hostLevel = levelID
	host, err := netplay.StartHost(netplay.HostOptions{
		ServerName: serverName, HostName: name, Port: port, MaxPlayers: maxPlayers,
		YorpCount: yorps, GargCount: gargs, ScoreLimit: score,
	})
	if err != nil {
		return err
	}
	st.host = host
	st.joinName = name
	return nil
}

func (st *menuState) beginJoin() error {
	addr := strings.TrimSpace(st.joinAddr)
	if addr == "" {
		return errors.New("enter a host address or pick a discovered game")
	}
	name := strings.TrimSpace(st.joinName)
	if name == "" {
		name = "Keen"
	}
	client, err := netplay.Join(addr, name)
	if err != nil {
		return err
	}
	if st.discoverCancel != nil {
		st.discoverCancel()
		st.discoverCancel = nil
	}
	st.discoverCh = nil
	st.discovering = false
	st.client = client
	st.joinName = name
	return nil
}

func (st *menuState) handleInput(in uiInput, w, h float32, g *gameRuntime) menuAction {
	switch st.screen {
	case screenMain:
		rects := mainButtonRects(w, h)
		hover := -1
		for i, r := range rects {
			if r.contains(in.MouseX, in.MouseY) {
				hover = i
			}
		}
		if in.pressed(keyUp) {
			st.mainSel = (st.mainSel + 5) % 6
		}
		if in.pressed(keyDown) {
			st.mainSel = (st.mainSel + 1) % 6
		}
		if hover >= 0 && (in.MouseMoved || in.Clicked) {
			st.mainSel = hover
		}
		activate := in.pressed(keyEnter) || in.pressed(int(' '))
		if in.Clicked {
			for i, r := range rects {
				if r.contains(in.ClickX, in.ClickY) {
					st.mainSel = i
					activate = true
				}
			}
		}
		if !activate {
			return actNone
		}
		switch st.mainSel {
		case 0:
			return actSolo
		case 1:
			return actOpenLevels
		case 2:
			return actOpenHostSetup
		case 3:
			return actOpenJoin
		case 4:
			return actOpenOptions
		case 5:
			return actQuit
		}
	case screenHostSetup:
		return st.handleHostSetup(in, w, h)
	case screenJoin:
		return st.handleJoin(in, w, h)
	case screenLobby:
		return st.handleLobby(in, w, h)
	case screenOptions:
		return st.handleOptions(in, w, h, g)
	case screenLevels:
		return st.handleLevels(in, w, h, g)
	case screenLevelForm:
		return st.handleLevelForm(in, w, h, g)
	}
	return actNone
}

func editField(value *string, in uiInput, maxLen int, numeric bool) {
	if in.pressed(keyBackspace) {
		runes := []rune(*value)
		if len(runes) > 0 {
			*value = string(runes[:len(runes)-1])
		}
	}
	for _, r := range in.Text {
		if r < 32 || r > 126 {
			continue
		}
		if numeric && (r < '0' || r > '9') {
			continue
		}
		if len([]rune(*value)) >= maxLen {
			break
		}
		*value += string(r)
	}
}

func (st *menuState) hostFieldValue(i int) *string {
	switch i {
	case 0:
		return &st.hostName
	case 1:
		return &st.serverName
	case 2:
		return &st.portText
	case 3:
		return &st.maxText
	case 4:
		return &st.yorpText
	case 5:
		return &st.gargText
	case 6:
		return &st.scoreText
	default:
		return &st.hostLevel
	}
}

func (st *menuState) handleHostSetup(in uiInput, w, h float32) menuAction {
	if in.pressed(keyEscape) {
		st.screen = screenMain
		st.status = ""
		return actNone
	}
	fields := hostFieldRects(w, h)
	start, back := hostButtonRects(w, h)
	if in.pressed(keyTab) {
		st.hostActive = (st.hostActive + 1) % len(fields)
	}
	if in.Clicked {
		for i, r := range fields {
			if r.contains(in.ClickX, in.ClickY) {
				st.hostActive = i
			}
		}
	}
	// Only feed typed text when not interacting with a button click.
	if !(in.Clicked && (start.contains(in.ClickX, in.ClickY) || back.contains(in.ClickX, in.ClickY))) {
		numeric := st.hostActive >= 2 && st.hostActive <= 6
		maxLen := 24
		if numeric {
			maxLen = 5
		}
		editField(st.hostFieldValue(st.hostActive), in, maxLen, numeric)
	}
	if in.pressed(keyEnter) || (in.Clicked && start.contains(in.ClickX, in.ClickY)) {
		return actHostBegin
	}
	if in.Clicked && back.contains(in.ClickX, in.ClickY) {
		st.screen = screenMain
		st.status = ""
	}
	return actNone
}

func (st *menuState) handleJoin(in uiInput, w, h float32) menuAction {
	if in.pressed(keyEscape) {
		if st.discoverCancel != nil {
			st.discoverCancel()
			st.discoverCancel = nil
		}
		st.discoverCh = nil
		st.discovering = false
		st.screen = screenMain
		st.status = ""
		return actNone
	}
	nameR, addrR := joinFieldRects(w, h)
	searchR, joinR, backR := joinButtonRects(w, h)
	rows := joinRowRects(w, h, len(st.sessions))
	if in.pressed(keyTab) {
		st.joinActive = (st.joinActive + 1) % 2
	}
	if in.Clicked {
		if nameR.contains(in.ClickX, in.ClickY) {
			st.joinActive = 0
		}
		if addrR.contains(in.ClickX, in.ClickY) {
			st.joinActive = 1
		}
	}
	if st.joinActive == 0 {
		editField(&st.joinName, in, 20, false)
	} else {
		editField(&st.joinAddr, in, 32, false)
	}
	if in.Clicked {
		if searchR.contains(in.ClickX, in.ClickY) {
			return actRefreshLAN
		}
		if joinR.contains(in.ClickX, in.ClickY) {
			return actJoinConnect
		}
		if backR.contains(in.ClickX, in.ClickY) {
			if st.discoverCancel != nil {
				st.discoverCancel()
				st.discoverCancel = nil
			}
			st.discoverCh = nil
			st.discovering = false
			st.screen = screenMain
			st.status = ""
			return actNone
		}
		for i, r := range rows {
			if r.contains(in.ClickX, in.ClickY) && i < len(st.sessions) {
				st.joinAddr = st.sessions[i].Addr
				st.joinActive = 1
			}
		}
	}
	if in.pressed(keyEnter) {
		return actJoinConnect
	}
	return actNone
}

func (st *menuState) handleLobby(in uiInput, w, h float32) menuAction {
	isHost := st.lobbyHost && st.host != nil
	if in.pressed(keyEscape) {
		return actLeaveLobby
	}
	startR, leaveR := lobbyButtonRects(w, h, isHost)
	if in.pressed(keyUp) || in.pressed(keyDown) {
		if isHost {
			st.lobbySel = 1 - st.lobbySel
		} else {
			st.lobbySel = 0
		}
	}
	if in.Clicked {
		if isHost && startR.contains(in.ClickX, in.ClickY) {
			st.lobbySel = 1
			return actStartHostGame
		}
		if leaveR.contains(in.ClickX, in.ClickY) {
			return actLeaveLobby
		}
	}
	if in.pressed(keyEnter) {
		if isHost && st.lobbySel == 0 {
			return actStartHostGame
		}
		if !isHost || st.lobbySel == 1 {
			return actLeaveLobby
		}
	}
	return actNone
}

const optionRowCount = 10

func optionPanelRect(w, h float32) uiRect {
	return uiRect{X: w*0.5 - 380, Y: h*0.5 - 350, W: 760, H: 700}
}

func optionRowY(w, h float32, index int) float32 {
	return h*0.5 - 254 + float32(index)*44
}

func optionArrowRects(w, h float32, index int) (uiRect, uiRect) {
	cx := w * 0.5
	y := optionRowY(w, h, index) - 4
	return uiRect{X: cx + 86, Y: y, W: 48, H: 38}, uiRect{X: cx + 274, Y: y, W: 48, H: 38}
}

func optionBackRect(w, h float32) uiRect {
	return uiRect{X: w*0.5 - 110, Y: h*0.5 + 212, W: 220, H: 44}
}

func (st *menuState) adjustOption(index, dir int, g *gameRuntime) {
	s := g.settings
	switch index {
	case 0:
		s.MasterVolume = clamp01f(s.MasterVolume + float32(dir)*0.05)
	case 1:
		s.SFXVolume = clamp01f(s.SFXVolume + float32(dir)*0.05)
	case 2:
		s.AmbienceVolume = clamp01f(s.AmbienceVolume + float32(dir)*0.05)
	case 3:
		s.Gore = (s.Gore + dir + 3) % 3
	case 4:
		s.MouseSensitivity += float32(dir) * 0.1
		if s.MouseSensitivity < 0.3 {
			s.MouseSensitivity = 0.3
		}
		if s.MouseSensitivity > 2.5 {
			s.MouseSensitivity = 2.5
		}
	case 5:
		s.Exposure += float32(dir) * 0.05
		if s.Exposure < 0.5 {
			s.Exposure = 0.5
		}
		if s.Exposure > 2.5 {
			s.Exposure = 2.5
		}
	case 6:
		if dir != 0 {
			s.Bloom = !s.Bloom
		}
	case 7:
		if dir != 0 {
			s.FXAA = !s.FXAA
		}
	case 8:
		if dir != 0 {
			s.Shadows = !s.Shadows
		}
	case 9:
		if dir != 0 {
			s.SSAO = !s.SSAO
		}
	}
	g.applySettings(s)
	g.playUISound("shared/audio/audio/ui_click", 0.35)
}

func clamp01f(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (st *menuState) handleOptions(in uiInput, w, h float32, g *gameRuntime) menuAction {
	if in.pressed(keyEscape) {
		st.screen = screenMain
		g.playUISound("shared/audio/audio/ui_back", 0.4)
		return actNone
	}
	if in.pressed(keyUp) {
		st.optionsSel = (st.optionsSel + optionRowCount - 1) % optionRowCount
	}
	if in.pressed(keyDown) {
		st.optionsSel = (st.optionsSel + 1) % optionRowCount
	}
	dir := 0
	if in.pressed(keyLeft) || in.pressed(int('a')) {
		dir = -1
	}
	if in.pressed(keyRight) || in.pressed(int('d')) {
		dir = 1
	}
	back := optionBackRect(w, h)
	if in.Clicked {
		for i := 0; i < optionRowCount; i++ {
			l, r := optionArrowRects(w, h, i)
			if l.contains(in.ClickX, in.ClickY) {
				st.optionsSel = i
				dir = -1
			} else if r.contains(in.ClickX, in.ClickY) {
				st.optionsSel = i
				dir = 1
			}
		}
		if back.contains(in.ClickX, in.ClickY) {
			st.screen = screenMain
			g.playUISound("shared/audio/audio/ui_back", 0.4)
			return actNone
		}
	}
	if dir != 0 {
		st.adjustOption(st.optionsSel, dir, g)
	}
	return actNone
}

func (st *menuState) drawOptions(b *ui.Batch, w, h float32, in uiInput, g *gameRuntime) {
	cx := w * 0.5
	panel := optionPanelRect(w, h)
	drawPanel(b, panel.X, panel.Y, panel.W, panel.H)
	b.TextCentered(cx, panel.Y+24, 4, "OPTIONS", ui.ColorWhite)
	b.TextCentered(cx, panel.Y+70, 1.6, "CHANGES APPLY IMMEDIATELY AND ARE SAVED FOR THE NEXT RUN", ui.ColorDim)
	s := g.settings
	goreNames := []string{"OFF", "REDUCED", "FULL"}
	onOff := func(v bool) string {
		if v {
			return "ON"
		}
		return "OFF"
	}
	values := []string{
		fmt.Sprintf("%d%%", int(s.MasterVolume*100+0.5)),
		fmt.Sprintf("%d%%", int(s.SFXVolume*100+0.5)),
		fmt.Sprintf("%d%%", int(s.AmbienceVolume*100+0.5)),
		goreNames[s.Gore],
		fmt.Sprintf("%.1fX", s.MouseSensitivity),
		fmt.Sprintf("%.2f", s.Exposure),
		onOff(s.Bloom),
		onOff(s.FXAA),
		onOff(s.Shadows),
		onOff(s.SSAO),
	}
	labels := []string{
		"MASTER VOLUME", "SFX VOLUME", "AMBIENCE VOLUME", "GORE / BLOOD EFFECTS",
		"MOUSE SENSITIVITY", "EXPOSURE", "HDR BLOOM", "FXAA", "SUN SHADOWS", "SSAO",
	}
	for i := 0; i < optionRowCount; i++ {
		y := optionRowY(w, h, i)
		selected := i == st.optionsSel
		if selected {
			b.Rect(panel.X+28, y-6, panel.W-56, 44, ui.RGBA(0.12, 0.26, 0.30, 0.6))
			b.Outline(panel.X+28, y-6, panel.W-56, 44, 1, ui.ColorLine)
		}
		labelColor := ui.ColorWhite
		if selected {
			labelColor = ui.ColorGold
		}
		b.Text(panel.X+48, y, 2.1, labels[i], labelColor)
		l, r := optionArrowRects(w, h, i)
		drawButton(b, l, "<", l.contains(in.MouseX, in.MouseY), 2.6)
		drawButton(b, r, ">", r.contains(in.MouseX, in.MouseY), 2.6)
		b.TextCentered(cx+204, y, 2.1, values[i], ui.ColorWhite)
	}
	back := optionBackRect(w, h)
	drawButton(b, back, "BACK", back.contains(in.MouseX, in.MouseY), 2.5)
	b.TextCentered(cx, panel.Y+panel.H-30, 1.5, "UP/DOWN SELECT   LEFT/RIGHT OR A/D ADJUST   ESC BACK", ui.ColorDim)
}

// ---- level selection and editor entry -------------------------------------

func (st *menuState) refreshLevels(g *gameRuntime) {
	if g == nil || g.library == nil {
		return
	}
	list, err := g.library.List()
	if err != nil {
		st.levelStatus = "LEVEL LIST FAILED: " + err.Error()
		return
	}
	st.levels = list
	if st.levelSel >= len(st.levels) {
		st.levelSel = len(st.levels) - 1
	}
	if st.levelSel < 0 {
		st.levelSel = 0
	}
}

func (st *menuState) selectedLevel() (levels.Summary, bool) {
	if st.levelSel < 0 || st.levelSel >= len(st.levels) {
		return levels.Summary{}, false
	}
	return st.levels[st.levelSel], true
}

func levelPanelRect(w, h float32) uiRect {
	pw := float32(940)
	if pw > w-40 {
		pw = w - 40
	}
	ph := float32(680)
	if ph > h-30 {
		ph = h - 30
	}
	return uiRect{X: w*0.5 - pw*0.5, Y: h*0.5 - ph*0.5, W: pw, H: ph}
}

func levelListRect(w, h float32) uiRect {
	p := levelPanelRect(w, h)
	return uiRect{X: p.X + 22, Y: p.Y + 80, W: p.W - 430, H: p.H - 142}
}

func levelVisibleRows(w, h float32) int {
	list := levelListRect(w, h)
	n := int((list.H - 12) / 40)
	if n < 1 {
		n = 1
	}
	return n
}

func levelRowRects(w, h float32, scroll, count int) []uiRect {
	list := levelListRect(w, h)
	visible := levelVisibleRows(w, h)
	rects := make([]uiRect, 0, visible)
	for i := 0; i < visible && scroll+i < count; i++ {
		rects = append(rects, uiRect{X: list.X + 8, Y: list.Y + 8 + float32(i)*40, W: list.W - 16, H: 36})
	}
	return rects
}

func levelActionRects(w, h float32) [7]uiRect {
	p := levelPanelRect(w, h)
	x := p.X + p.W - 386
	y0 := p.Y + 80
	var out [7]uiRect
	for i := range out {
		out[i] = uiRect{X: x, Y: y0 + float32(i)*54, W: 362, H: 44}
	}
	return out
}

func (st *menuState) clampLevelScroll(w, h float32) {
	visible := levelVisibleRows(w, h)
	if len(st.levels) == 0 {
		st.levelSel = 0
		st.levelScroll = 0
		return
	}
	if st.levelSel < 0 {
		st.levelSel = 0
	}
	if st.levelSel >= len(st.levels) {
		st.levelSel = len(st.levels) - 1
	}
	if st.levelSel < st.levelScroll {
		st.levelScroll = st.levelSel
	}
	if st.levelSel >= st.levelScroll+visible {
		st.levelScroll = st.levelSel - visible + 1
	}
	if st.levelScroll < 0 {
		st.levelScroll = 0
	}
	if st.levelScroll > len(st.levels)-visible && len(st.levels) > visible {
		st.levelScroll = len(st.levels) - visible
	}
}

func (st *menuState) handleLevels(in uiInput, w, h float32, g *gameRuntime) menuAction {
	if in.pressed(keyEscape) {
		st.screen = screenMain
		st.status = ""
		return actNone
	}
	actions := levelActionRects(w, h)
	if in.pressed(keyUp) {
		st.levelSel--
		st.clampLevelScroll(w, h)
	}
	if in.pressed(keyDown) {
		st.levelSel++
		st.clampLevelScroll(w, h)
	}
	if in.Clicked {
		rows := levelRowRects(w, h, st.levelScroll, len(st.levels))
		for i, r := range rows {
			if r.contains(in.ClickX, in.ClickY) {
				st.levelSel = st.levelScroll + i
				st.clampLevelScroll(w, h)
			}
		}
		for i, r := range actions {
			if !r.contains(in.ClickX, in.ClickY) {
				continue
			}
			switch i {
			case 0:
				return actPlayLevel
			case 1:
				return actEditLevel
			case 2:
				return actOpenLevelNew
			case 3:
				return actOpenLevelDuplicate
			case 4:
				return actOpenLevelRename
			case 5:
				return actDeleteLevel
			case 6:
				st.screen = screenMain
				st.status = ""
			}
		}
	}
	if in.pressed(keyEnter) {
		return actPlayLevel
	}
	return actNone
}

func (st *menuState) drawLevels(b *ui.Batch, w, h float32, in uiInput) {
	p := levelPanelRect(w, h)
	drawPanel(b, p.X, p.Y, p.W, p.H)
	b.TextCentered(w*0.5, p.Y+18, 4, "LEVELS / EDITOR", ui.ColorWhite)
	b.TextCentered(w*0.5, p.Y+54, 1.5, "SELECT A LEVEL TO PLAY OR EDIT. NEW LEVELS ARE STORED AS <NAME>.JSON", ui.ColorDim)
	list := levelListRect(w, h)
	b.Rect(list.X, list.Y, list.W, list.H, ui.RGBA(0.015, 0.025, 0.04, 0.9))
	b.Outline(list.X, list.Y, list.W, list.H, 2, ui.RGB(0.20, 0.30, 0.38))
	rows := levelRowRects(w, h, st.levelScroll, len(st.levels))
	if len(st.levels) == 0 {
		b.TextCentered(list.X+list.W*0.5, list.Y+list.H*0.5, 2, "NO LEVELS FOUND", ui.ColorDim)
	} else {
		for i, row := range rows {
			idx := st.levelScroll + i
			if idx >= len(st.levels) {
				break
			}
			info := st.levels[idx]
			hover := row.contains(in.MouseX, in.MouseY)
			selected := idx == st.levelSel
			fill := ui.RGBA(0.07, 0.10, 0.15, 0.92)
			border := ui.RGB(0.22, 0.32, 0.40)
			if selected {
				fill = ui.RGBA(0.14, 0.32, 0.36, 0.96)
				border = ui.ColorLine
			} else if hover {
				fill = ui.RGBA(0.10, 0.18, 0.24, 0.95)
			}
			b.Rect(row.X, row.Y, row.W, row.H, fill)
			b.Outline(row.X, row.Y, row.W, row.H, 1, border)
			styleTag := ""
			if info.Style != "" {
				styleTag = "  [" + info.Style + "]"
			}
			label := fmt.Sprintf("%s  -  %s%s", info.ID, info.Name, styleTag)
			color := ui.ColorWhite
			if info.Error != "" {
				label = fmt.Sprintf("%s  -  %s  [ERROR]", info.ID, info.Name)
				color = ui.ColorRed
			}
			if selected {
				color = ui.ColorGold
			}
			b.Text(row.X+12, row.Y+9, 1.9, label, color)
			tag := "disk"
			if info.Embedded {
				tag = "embedded"
			}
			b.TextRight(row.X+row.W-12, row.Y+11, 1.4, tag, ui.ColorDim)
		}
	}
	actions := levelActionRects(w, h)
	labels := []string{"PLAY", "EDIT", "NEW LEVEL", "DUPLICATE", "RENAME", "DELETE", "BACK"}
	for i, label := range labels {
		hover := actions[i].contains(in.MouseX, in.MouseY)
		drawButton(b, actions[i], label, hover, 2.3)
	}
	if st.levelStatus != "" {
		b.TextCentered(w*0.5, p.Y+p.H-28, 1.7, st.levelStatus, ui.ColorGold)
	} else {
		b.TextCentered(w*0.5, p.Y+p.H-28, 1.5, "UP/DOWN OR CLICK SELECT   ENTER PLAY   ESC BACK", ui.ColorDim)
	}
}

func styleSortRank(s assets.Style) (group int, episode int, name string) {
	switch {
	case s.Series == "keen" && s.Episode >= 1 && s.Episode <= 6:
		return 0, s.Episode, s.Name
	case strings.HasPrefix(s.Series, "keen"):
		return 1, s.Episode, s.Name
	case string(s.ID) == "arena":
		return 2, 0, s.Name
	default:
		return 3, s.Episode, s.Name
	}
}

func availableLevelStyles(g *gameRuntime) []assets.Style {
	if g == nil || g.store == nil || g.store.Pack() == nil {
		return nil
	}
	var out []assets.Style
	for _, style := range g.store.Pack().Styles {
		if style.ID == "shared" {
			continue
		}
		out = append(out, style)
	}
	sort.SliceStable(out, func(i, j int) bool {
		gi, ei, ni := styleSortRank(out[i])
		gj, ej, nj := styleSortRank(out[j])
		if gi != gj {
			return gi < gj
		}
		if ei != ej {
			return ei < ej
		}
		if ni != nj {
			return ni < nj
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (st *menuState) openLevelForm(mode int, defaultName string, g *gameRuntime) {
	st.levelFormMode = mode
	st.levelFormActive = 0
	st.levelStatus = ""
	st.levelStyle = 0
	if defaultName == "" {
		used := make(map[string]bool)
		for _, s := range st.levels {
			used[string(s.ID)] = true
		}
		for n := 1; n < 10000; n++ {
			candidate := fmt.Sprintf("level%d", n)
			if !used[candidate] {
				defaultName = candidate
				break
			}
		}
	}
	st.levelName = defaultName
	if mode == 1 {
		if sel, ok := st.selectedLevel(); ok && sel.Style != "" {
			styles := availableLevelStyles(g)
			for i, style := range styles {
				if string(style.ID) == sel.Style {
					st.levelStyle = i
					break
				}
			}
		}
	}
	st.screen = screenLevelForm
}

func levelFormPanelRect(w, h float32) uiRect {
	pw := float32(740)
	if pw > w-40 {
		pw = w - 40
	}
	return uiRect{X: w*0.5 - pw*0.5, Y: h*0.5 - 210, W: pw, H: 420}
}

func levelFormNameRect(w, h float32) uiRect {
	p := levelFormPanelRect(w, h)
	return uiRect{X: p.X + 80, Y: p.Y + 120, W: p.W - 160, H: 50}
}

func levelFormBaseRect(w, h float32) uiRect {
	p := levelFormPanelRect(w, h)
	return uiRect{X: p.X + 80, Y: p.Y + 236, W: p.W - 260, H: 46}
}

func levelFormBaseArrows(w, h float32) (uiRect, uiRect) {
	p := levelFormPanelRect(w, h)
	y := p.Y + 236
	return uiRect{X: p.X + p.W - 170, Y: y, W: 48, H: 46},
		uiRect{X: p.X + p.W - 114, Y: y, W: 48, H: 46}
}

func levelFormButtonRects(w, h float32) (uiRect, uiRect) {
	p := levelFormPanelRect(w, h)
	y := p.Y + p.H - 78
	return uiRect{X: w*0.5 - 250, Y: y, W: 230, H: 48},
		uiRect{X: w*0.5 + 20, Y: y, W: 230, H: 48}
}

func (st *menuState) handleLevelForm(in uiInput, w, h float32, g *gameRuntime) menuAction {
	if in.pressed(keyEscape) {
		return actLevelFormCancel
	}
	styles := availableLevelStyles(g)
	fieldCount := 2
	if st.levelFormMode == 2 {
		fieldCount = 1
	}
	if in.pressed(keyTab) {
		st.levelFormActive = (st.levelFormActive + 1) % fieldCount
	}
	nameR := levelFormNameRect(w, h)
	styleR := levelFormBaseRect(w, h)
	leftR, rightR := levelFormBaseArrows(w, h)
	okR, cancelR := levelFormButtonRects(w, h)
	if st.levelFormMode != 2 && in.pressed(keyUp) {
		st.levelFormActive = (st.levelFormActive + fieldCount - 1) % fieldCount
	}
	if st.levelFormMode != 2 && in.pressed(keyDown) {
		st.levelFormActive = (st.levelFormActive + 1) % fieldCount
	}
	if in.Clicked {
		if nameR.contains(in.ClickX, in.ClickY) {
			st.levelFormActive = 0
		}
		if st.levelFormMode != 2 {
			if styleR.contains(in.ClickX, in.ClickY) || leftR.contains(in.ClickX, in.ClickY) || rightR.contains(in.ClickX, in.ClickY) {
				st.levelFormActive = 1
			}
			if leftR.contains(in.ClickX, in.ClickY) && len(styles) > 0 {
				st.levelStyle = (st.levelStyle + len(styles) - 1) % len(styles)
			}
			if rightR.contains(in.ClickX, in.ClickY) && len(styles) > 0 {
				st.levelStyle = (st.levelStyle + 1) % len(styles)
			}
		}
		if okR.contains(in.ClickX, in.ClickY) {
			return actLevelFormSubmit
		}
		if cancelR.contains(in.ClickX, in.ClickY) {
			return actLevelFormCancel
		}
	}
	if st.levelFormActive == 0 {
		editField(&st.levelName, in, 48, false)
	} else if st.levelFormMode != 2 && len(styles) > 0 {
		if in.pressed(keyLeft) || in.pressed(int('a')) {
			st.levelStyle = (st.levelStyle + len(styles) - 1) % len(styles)
		}
		if in.pressed(keyRight) || in.pressed(int('d')) {
			st.levelStyle = (st.levelStyle + 1) % len(styles)
		}
	}
	if in.pressed(keyEnter) {
		return actLevelFormSubmit
	}
	return actNone
}

func (st *menuState) drawLevelForm(b *ui.Batch, w, h float32, in uiInput, g *gameRuntime) {
	p := levelFormPanelRect(w, h)
	drawPanel(b, p.X, p.Y, p.W, p.H)
	title := "NEW LEVEL"
	switch st.levelFormMode {
	case 1:
		title = "DUPLICATE LEVEL"
	case 2:
		title = "RENAME LEVEL"
	}
	b.TextCentered(w*0.5, p.Y+20, 4, title, ui.ColorWhite)
	hint := "CREATES A BLANK 1M-GRID LEVEL IN THE CHOSEN STYLE"
	if st.levelFormMode == 1 {
		hint = "COPIES THE LEVEL IN THE CHOSEN STYLE"
	} else if st.levelFormMode == 2 {
		hint = "RENAMING UPDATES THE FILE NAME AND LEVEL ID"
	}
	b.TextCentered(w*0.5, p.Y+60, 1.5, hint, ui.ColorDim)
	nameR := levelFormNameRect(w, h)
	drawTextField(b, nameR, "LEVEL NAME / FILE ID (LOWERCASE, DIGITS, _ OR -)", st.levelName, st.levelFormActive == 0, 2.2)
	if st.levelFormMode != 2 {
		styles := availableLevelStyles(g)
		styleR := levelFormBaseRect(w, h)
		styleLabel := "STYLE"
		styleValue := "<no styles available>"
		if len(styles) > 0 {
			if st.levelStyle < 0 || st.levelStyle >= len(styles) {
				st.levelStyle = 0
			}
			sel := styles[st.levelStyle]
			styleValue = fmt.Sprintf("%s  -  %s", sel.ID, sel.Name)
		}
		styleColor := ui.ColorWhite
		border := ui.RGB(0.30, 0.36, 0.44)
		if st.levelFormActive == 1 {
			border = ui.ColorLine
			styleColor = ui.ColorGold
		}
		b.Text(styleR.X+12, styleR.Y-15, 1.5, styleLabel, ui.ColorDim)
		b.Rect(styleR.X, styleR.Y, styleR.W, styleR.H, ui.RGBA(0.02, 0.035, 0.055, 0.96))
		b.Outline(styleR.X, styleR.Y, styleR.W, styleR.H, 2, border)
		b.Text(styleR.X+12, styleR.Y+12, 2.0, styleValue, styleColor)
		leftR, rightR := levelFormBaseArrows(w, h)
		drawButton(b, leftR, "<", leftR.contains(in.MouseX, in.MouseY), 2.4)
		drawButton(b, rightR, ">", rightR.contains(in.MouseX, in.MouseY), 2.4)
	}
	okR, cancelR := levelFormButtonRects(w, h)
	okLabel := "CREATE"
	if st.levelFormMode == 1 {
		okLabel = "DUPLICATE"
	} else if st.levelFormMode == 2 {
		okLabel = "RENAME"
	}
	drawButton(b, okR, okLabel, okR.contains(in.MouseX, in.MouseY), 2.4)
	drawButton(b, cancelR, "CANCEL", cancelR.contains(in.MouseX, in.MouseY), 2.4)
	if st.levelStatus != "" {
		b.TextCentered(w*0.5, p.Y+p.H-108, 1.6, st.levelStatus, ui.ColorRed)
	}
	b.TextCentered(w*0.5, p.Y+p.H-34, 1.4, "TAB FIELD   TYPE TO EDIT   LEFT/RIGHT PICK STYLE   ENTER CONFIRM   ESC BACK", ui.ColorDim)
}

func blankLevelForStyle(id levels.LevelID, name, style string) *levels.Level {
	props, _ := json.Marshal(levels.SpawnProps{Slot: 1})
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            id,
		Name:          name,
		Style:         style,
		Metadata: levels.Metadata{
			Author: defaultPlayerName(),
			Notes:  "Created in the GoKeen editor.",
		},
		Environment: levels.Environment{
			Ambient: levels.RGB{0.20, 0.20, 0.24},
			Sun: &levels.Sun{
				Direction: levels.Vec3{-0.4, -1, 0.2},
				Color:     levels.RGB{1, 1, 1},
				Intensity: 1,
			},
		},
		Rules:    &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Geometry: []levels.GeometryInstance{},
		Tiles:    []levels.TileSpec{},
		Spawn:    levels.Spawn{Position: levels.Vec3{0, 0, 0}, Rotation: levels.Euler{}},
		Entities: []levels.EntitySpec{{
			ID: "keen_spawn_01", Type: "keen_spawn",
			Transform:  levels.TransformSpec{Position: levels.Vec3{0, 0, 0}, Rotation: levels.Euler{}},
			Properties: props,
		}},
		Lights:   []levels.LightSpec{},
		Triggers: []levels.TriggerSpec{},
	}
}

func (st *menuState) submitLevelForm(g *gameRuntime) error {
	name := strings.TrimSpace(st.levelName)
	if !levels.ValidLevelName(name) {
		return errors.New("name must use lowercase letters, digits, underscore or hyphen")
	}
	newID := levels.LevelID(name)
	if st.levelFormMode == 2 {
		sel, ok := st.selectedLevel()
		if !ok {
			return errors.New("no level selected")
		}
		if string(sel.ID) == name {
			return nil
		}
		for _, existing := range st.levels {
			if existing.ID == newID {
				return fmt.Errorf("level %q already exists", name)
			}
		}
		if err := g.library.Rename(sel.ID, newID); err != nil {
			return err
		}
		st.refreshLevels(g)
		for i, s := range st.levels {
			if s.ID == newID {
				st.levelSel = i
				break
			}
		}
		st.levelStatus = "RENAMED TO " + name
		return nil
	}
	for _, existing := range st.levels {
		if existing.ID == newID {
			return fmt.Errorf("level %q already exists", name)
		}
	}
	styles := availableLevelStyles(g)
	if len(styles) == 0 {
		return errors.New("no styles available")
	}
	if st.levelStyle < 0 || st.levelStyle >= len(styles) {
		st.levelStyle = 0
	}
	chosen := styles[st.levelStyle]
	var out *levels.Level
	if st.levelFormMode == 1 {
		sel, ok := st.selectedLevel()
		if !ok || sel.Error != "" {
			return errors.New("pick a valid base level to duplicate")
		}
		base, _, err := g.library.Load(sel.ID)
		if err != nil {
			return fmt.Errorf("base level %q: %w", sel.ID, err)
		}
		data, err := levels.Marshal(base)
		if err != nil {
			return err
		}
		var copyLvl levels.Level
		if err := json.Unmarshal(data, &copyLvl); err != nil {
			return err
		}
		out = &copyLvl
		out.ID = newID
		out.Name = name
		out.Style = string(chosen.ID)
		if out.Rules == nil {
			out.Rules = &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession}
		}
	} else {
		out = blankLevelForStyle(newID, name, string(chosen.ID))
	}
	if err := g.library.Save(out); err != nil {
		return err
	}
	st.refreshLevels(g)
	for i, s := range st.levels {
		if s.ID == newID {
			st.levelSel = i
			break
		}
	}
	st.levelStatus = "CREATED " + name + " IN STYLE " + string(chosen.ID)
	return nil
}

func (st *menuState) playSelectedLevel(g *gameRuntime) (quit bool, err error) {
	sel, ok := st.selectedLevel()
	if !ok {
		st.levelStatus = "NO LEVEL SELECTED"
		return false, nil
	}
	if sel.Error != "" {
		st.levelStatus = sel.Error
		return false, nil
	}
	lvl, _, err := g.library.Load(sel.ID)
	if err != nil {
		st.levelStatus = err.Error()
		return false, nil
	}
	if lvl.Rules == nil || lvl.Rules.Runtime != levels.RuntimeSession {
		st.levelStatus = "LEGACY LEVEL: EDIT IT OR RUN WITH -level " + string(sel.ID)
		return false, nil
	}
	_, quit, err = g.playArena(sel.ID)
	if err != nil {
		return false, err
	}
	if quit {
		return true, nil
	}
	return false, nil
}

// ---- layouts -------------------------------------------------------------

func mainButtonRects(w, h float32) [6]uiRect {
	bw, bh, gap := float32(340), float32(46), float32(9)
	x := w*0.5 - bw*0.5
	y0 := h*0.5 - 158
	var out [6]uiRect
	for i := range out {
		out[i] = uiRect{X: x, Y: y0 + float32(i)*(bh+gap), W: bw, H: bh}
	}
	return out
}

func hostFieldRects(w, h float32) [8]uiRect {
	cx := w * 0.5
	y0 := h*0.5 - 210
	var out [8]uiRect
	for i := range out {
		row := i / 2
		col := i % 2
		x := cx - 300 + float32(col)*320
		y := y0 + float32(row)*76
		out[i] = uiRect{X: x, Y: y, W: 280, H: 46}
	}
	return out
}

func hostButtonRects(w, h float32) (uiRect, uiRect) {
	cx := w * 0.5
	y := h*0.5 + 200
	return uiRect{X: cx - 320, Y: y, W: 320, H: 52}, uiRect{X: cx + 40, Y: y, W: 280, H: 52}
}

func joinFieldRects(w, h float32) (uiRect, uiRect) {
	cx := w * 0.5
	y := h*0.5 - 180
	return uiRect{X: cx - 350, Y: y, W: 250, H: 50}, uiRect{X: cx - 60, Y: y, W: 410, H: 50}
}

func joinButtonRects(w, h float32) (uiRect, uiRect, uiRect) {
	cx := w * 0.5
	y := h*0.5 - 94
	return uiRect{X: cx - 350, Y: y, W: 210, H: 46},
		uiRect{X: cx - 100, Y: y, W: 190, H: 46},
		uiRect{X: cx + 130, Y: y, W: 160, H: 46}
}

func joinListRect(w, h float32) uiRect {
	cx := w * 0.5
	return uiRect{X: cx - 350, Y: h*0.5 - 22, W: 700, H: 250}
}

func joinRowRects(w, h float32, count int) []uiRect {
	panel := joinListRect(w, h)
	rows := make([]uiRect, count)
	for i := range rows {
		if i >= 5 {
			break
		}
		rows[i] = uiRect{X: panel.X + 12, Y: panel.Y + 42 + float32(i)*38, W: panel.W - 24, H: 34}
	}
	return rows[:minInt(len(rows), 5)]
}

func lobbyButtonRects(w, h float32, isHost bool) (uiRect, uiRect) {
	y := h*0.5 + 205
	if isHost {
		return uiRect{X: w*0.5 - 240, Y: y, W: 220, H: 52}, uiRect{X: w*0.5 + 20, Y: y, W: 220, H: 52}
	}
	return uiRect{}, uiRect{X: w*0.5 - 110, Y: y, W: 220, H: 52}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---- drawing -------------------------------------------------------------

func (st *menuState) drawMain(b *ui.Batch, w, h float32, in uiInput) {
	cx := w * 0.5
	b.TextCentered(cx, h*0.13, 8, "GOKEEN", ui.ColorWhite)
	b.TextCentered(cx, h*0.13+84, 2, "PRACTICE ARENA  /  KEENS VS ALIENS  /  LAN SKIRMISH", ui.ColorLine)
	rects := mainButtonRects(w, h)
	labels := []string{"SOLO PRACTICE", "LEVELS / EDITOR", "HOST LAN GAME", "JOIN LAN GAME", "OPTIONS", "QUIT"}
	for i, label := range labels {
		hovered := i == st.mainSel || rects[i].contains(in.MouseX, in.MouseY)
		scale := float32(3)
		if hovered {
			scale = 3.2
		}
		drawButton(b, rects[i], label, hovered, scale)
	}
	if st.status != "" {
		msgW := ui.TextWidth(st.status, 2) + 36
		if msgW > w-80 {
			msgW = w - 80
		}
		b.Rect(cx-msgW*0.5, h-112, msgW, 44, ui.RGBA(0.02, 0.03, 0.05, 0.8))
		b.TextCentered(cx, h-103, 2, st.status, ui.ColorGold)
	}
	b.TextCentered(cx, h-42, 1.6, "W/A/S/D MOVE   MOUSE AIM   F/LMB FIRE   R RELOAD   SPACE JUMP   ESC MENU", ui.ColorDim)
	b.TextRight(w-30, h-42, 1.6, "GOKEEN", ui.RGB(0.24, 0.34, 0.42))
}

func (st *menuState) drawHostSetup(b *ui.Batch, w, h float32, in uiInput) {
	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(650)
	drawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	b.TextCentered(cx, cy-ph*0.5+24, 4, "HOST LAN GAME", ui.ColorWhite)
	b.TextCentered(cx, cy-ph*0.5+70, 1.6, "PLAYERS ON YOUR LAN CAN FIND THIS GAME IN THE JOIN MENU", ui.ColorDim)
	fields := hostFieldRects(w, h)
	labels := []string{"PLAYER NAME", "SERVER NAME", "PORT", "MAX HUMANS (INCLUDING YOU)", "YORP BOTS", "GARG BOTS", "SCORE LIMIT (0 = ENDLESS)", "LEVEL ID (E.G. ARENA)"}
	for i, r := range fields {
		drawTextField(b, r, labels[i], *st.hostFieldValue(i), i == st.hostActive, 2.2)
	}
	start, back := hostButtonRects(w, h)
	drawButton(b, start, "START HOSTING", start.contains(in.MouseX, in.MouseY), 2.5)
	drawButton(b, back, "BACK", back.contains(in.MouseX, in.MouseY), 2.5)
	if st.status != "" {
		b.TextCentered(cx, cy+ph*0.5-66, 2, st.status, ui.ColorRed)
	}
	b.TextCentered(cx, cy+ph*0.5-30, 1.5, "TAB NEXT FIELD   ENTER START   ESC BACK", ui.ColorDim)
}

func (st *menuState) drawJoin(b *ui.Batch, w, h float32, in uiInput) {
	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(600)
	drawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	b.TextCentered(cx, cy-ph*0.5+20, 4, "JOIN LAN GAME", ui.ColorWhite)
	nameR, addrR := joinFieldRects(w, h)
	drawTextField(b, nameR, "PLAYER NAME", st.joinName, st.joinActive == 0, 2.2)
	drawTextField(b, addrR, "HOST ADDRESS (IP:PORT)", st.joinAddr, st.joinActive == 1, 2.2)
	searchR, joinR, backR := joinButtonRects(w, h)
	drawButton(b, searchR, "SEARCH LAN", searchR.contains(in.MouseX, in.MouseY), 2.3)
	drawButton(b, joinR, "JOIN", joinR.contains(in.MouseX, in.MouseY), 2.3)
	drawButton(b, backR, "BACK", backR.contains(in.MouseX, in.MouseY), 2.3)
	list := joinListRect(w, h)
	b.Rect(list.X, list.Y, list.W, list.H, ui.RGBA(0.015, 0.025, 0.04, 0.9))
	b.Outline(list.X, list.Y, list.W, list.H, 2, ui.RGB(0.20, 0.30, 0.38))
	b.Text(list.X+16, list.Y+12, 2.2, "LAN GAMES", ui.ColorDim)
	if st.discovering {
		b.TextRight(list.X+list.W-16, list.Y+12, 2.0, "SEARCHING...", ui.ColorGold)
	} else {
		b.TextRight(list.X+list.W-16, list.Y+12, 2.0, fmt.Sprintf("%d FOUND", len(st.sessions)), ui.ColorDim)
	}
	rows := joinRowRects(w, h, len(st.sessions))
	if len(st.sessions) == 0 {
		msg := "NO GAMES FOUND YET"
		if st.discovering {
			msg = "LISTENING FOR LAN BEACONS..."
		}
		b.TextCentered(cx, list.Y+list.H*0.5, 2.2, msg, ui.ColorDim)
	} else {
		for i, row := range rows {
			info := st.sessions[i]
			hover := row.contains(in.MouseX, in.MouseY)
			fill := ui.RGBA(0.07, 0.10, 0.15, 0.92)
			if hover {
				fill = ui.RGBA(0.14, 0.32, 0.36, 0.95)
			}
			b.Rect(row.X, row.Y, row.W, row.H, fill)
			b.Outline(row.X, row.Y, row.W, row.H, 1, ui.RGB(0.25, 0.36, 0.44))
			label := fmt.Sprintf("%s  -  HOST %s  -  %d/%d", info.ServerName, info.HostName, info.Humans, info.MaxPlayers)
			b.Text(row.X+10, row.Y+8, 1.8, label, ui.ColorWhite)
			b.TextRight(row.X+row.W-10, row.Y+8, 1.6, info.Addr, ui.ColorLine)
		}
	}
	if st.status != "" {
		b.TextCentered(cx, cy+ph*0.5-42, 1.9, st.status, ui.ColorGold)
	}
	b.TextCentered(cx, cy+ph*0.5-20, 1.4, "TAB NEXT FIELD   CLICK A GAME TO FILL ADDRESS   ENTER JOIN   ESC BACK", ui.ColorDim)
}

func (st *menuState) drawLobby(b *ui.Batch, w, h float32, in uiInput) {
	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(600)
	drawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	var lobby netplay.LobbyState
	isHost := st.lobbyHost && st.host != nil
	if isHost {
		lobby = st.host.Lobby()
	} else if st.client != nil {
		lobby = st.client.Lobby()
	}
	b.TextCentered(cx, cy-ph*0.5+22, 4, "LOBBY", ui.ColorWhite)
	b.TextCentered(cx, cy-ph*0.5+68, 2.2, lobby.ServerName, ui.ColorLine)
	addrText := "HOST: " + strings.TrimSpace(st.joinAddr)
	if isHost {
		addrText = "LAN ADDRESS: " + shareAddress(lobby.Port)
	} else if st.client != nil {
		addrText = "CONNECTED TO: " + st.client.HostAddr()
	}
	b.TextCentered(cx, cy-ph*0.5+100, 1.6, addrText, ui.ColorDim)

	// Roster panel.
	rx, ry, rw, rh := cx-330, cy-108, float32(380), float32(250)
	b.Rect(rx, ry, rw, rh, ui.RGBA(0.02, 0.035, 0.055, 0.9))
	b.Outline(rx, ry, rw, rh, 2, ui.RGB(0.20, 0.30, 0.38))
	b.Text(rx+16, ry+12, 2.2, fmt.Sprintf("KEEN TEAM  %d/%d", lobby.HumanCount(), lobby.MaxPlayers), ui.ColorDim)
	for i, p := range lobby.Players {
		if i >= 6 {
			break
		}
		y := ry + 52 + float32(i)*34
		tag := ""
		if p.IsHost {
			tag = "  [HOST]"
		}
		if !p.Connected {
			tag += "  [OFFLINE]"
		}
		line := fmt.Sprintf("%d   %s%s", p.Slot+1, p.Name, tag)
		color := ui.ColorWhite
		if !p.Connected {
			color = ui.ColorDim
		}
		b.Text(rx+22, y, 2.2, line, color)
	}

	// Match settings panel.
	sx, sy, sw, sh := cx+66, cy-108, float32(264), float32(250)
	b.Rect(sx, sy, sw, sh, ui.RGBA(0.02, 0.035, 0.055, 0.9))
	b.Outline(sx, sy, sw, sh, 2, ui.RGB(0.20, 0.30, 0.38))
	b.Text(sx+16, sy+12, 2.2, "MATCH", ui.ColorDim)
	limit := "ENDLESS"
	if lobby.Settings.ScoreLimit > 0 {
		limit = strconv.Itoa(lobby.Settings.ScoreLimit)
	}
	lines := []string{
		"MAP   " + strings.ToUpper(lobby.Level),
		"HUMANS  KEENS",
		"BOTS    ALIENS",
		fmt.Sprintf("YORPS   %d", lobby.Settings.YorpCount),
		fmt.Sprintf("GARGS   %d", lobby.Settings.GargCount),
		"SCORE   " + limit,
	}
	for i, line := range lines {
		b.Text(sx+20, sy+52+float32(i)*30, 2.0, line, ui.ColorWhite)
	}

	startR, leaveR := lobbyButtonRects(w, h, isHost)
	if isHost {
		drawButton(b, startR, "START GAME", st.lobbySel == 0 || startR.contains(in.MouseX, in.MouseY), 2.5)
		drawButton(b, leaveR, "LEAVE LOBBY", st.lobbySel == 1 || leaveR.contains(in.MouseX, in.MouseY), 2.5)
	} else {
		_ = startR
		drawButton(b, leaveR, "LEAVE LOBBY", true, 2.5)
		b.TextCentered(cx, cy+168, 2.0, "WAITING FOR THE HOST TO START THE GAME...", ui.ColorGold)
	}
	if isHost {
		b.TextCentered(cx, cy+162, 1.5, "THE HOST PLAYS KEEN; ALIENS ARE BOTS CONTROLLED BY THE HOST", ui.ColorDim)
	}
	if st.status != "" {
		b.TextCentered(cx, cy+ph*0.5-30, 1.8, st.status, ui.ColorRed)
	} else {
		b.TextCentered(cx, cy+ph*0.5-28, 1.5, "ESC LEAVES THE LOBBY", ui.ColorDim)
	}
}

func shareAddress(port int) string {
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, addr := range addrs {
				var ip net.IP
				switch v := addr.(type) {
				case *net.IPNet:
					ip = v.IP
				case *net.IPAddr:
					ip = v.IP
				}
				if ip == nil || ip.IsLoopback() || ip.To4() == nil {
					continue
				}
				return net.JoinHostPort(ip.String(), strconv.Itoa(port))
			}
		}
	}
	return net.JoinHostPort("localhost", strconv.Itoa(port))
}
