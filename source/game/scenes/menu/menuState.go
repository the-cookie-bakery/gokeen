package menu

import "gokeen/engine/ui"
import "gokeen/game/netplay"
import gameui "gokeen/game/presentation/ui"
import "gokeen/levels"
import "context"
import "encoding/json"
import "errors"
import "fmt"
import "strconv"
import "strings"
import "time"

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

func (st *menuState) resetToMain(status string, g Host) {

	st.cleanup()
	player_name := st.hostName
	if player_name == "" {
		player_name = defaultPlayerName()
	}
	ns := newMenuState()
	ns.joinName = player_name
	ns.status = status
	*st = *ns
	g.Window().SetTitle("GoKeen")
	g.Window().ReleaseMouse()
	g.Window().SetCursorVisible(true)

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

func (st *menuState) beginHost(g Host) error {

	port, err := strconv.Atoi(strings.TrimSpace(st.portText))
	if (err != nil || port < 1 || port > 65535) == false {

		max_players, err := strconv.Atoi(strings.TrimSpace(st.maxText))
		if (err != nil || max_players < 1 || max_players > netplay.MaxPlayersLimit) == false {

			yorps, err := strconv.Atoi(strings.TrimSpace(st.yorpText))
			if (err != nil || yorps < 0 || yorps > 32) == false {

				gargs, err := strconv.Atoi(strings.TrimSpace(st.gargText))
				if (err != nil || gargs < 0 || gargs > 16) == false {

					score, err := strconv.Atoi(strings.TrimSpace(st.scoreText))
					if (err != nil || score < 0) == false {

						name := strings.TrimSpace(st.hostName)
						if name == "" {
							name = "Host"
						}
						server_name := strings.TrimSpace(st.serverName)
						if server_name == "" {
							server_name = name + "'s Arena"
						}
						levelID := strings.TrimSpace(st.hostLevel)
						if levelID == "" {
							levelID = "arena"
						}
						if g != nil && g.Library() != nil {
							if _, _, lerr := g.Library().Load(levels.LevelID(levelID)); lerr != nil {
								return fmt.Errorf("menu.menuState.BeginHost: Level %q: %w", levelID, lerr)
							}
						}
						st.hostLevel = levelID
						host, err := netplay.StartHost(netplay.HostOptions{
							ServerName: server_name, HostName: name, Port: port, MaxPlayers: max_players,
							YorpCount: yorps, GargCount: gargs, ScoreLimit: score,
							TeamMode: "coop", AutoBalance: true,
						})
						if err == nil {

							st.host = host
							st.joinName = name
							return nil

						} else {
							return err
						}

					} else {
						return errors.New("score limit must be 0 (endless) or positive")
					}

				} else {
					return errors.New("Garg bots must be between 0 and 16")
				}

			} else {
				return errors.New("Yorp bots must be between 0 and 32")
			}

		} else {
			return fmt.Errorf("menu.menuState.BeginHost: Max humans must be between 1 and %d", netplay.MaxPlayersLimit)
		}

	} else {
		return errors.New("port must be between 1 and 65535")
	}

}

func (st *menuState) beginJoin() error {

	addr := strings.TrimSpace(st.joinAddr)
	if addr != "" {

		name := strings.TrimSpace(st.joinName)
		if name == "" {
			name = "Keen"
		}
		client, err := netplay.Join(addr, name)
		if err == nil {

			if st.discoverCancel != nil {

				st.discoverCancel()
				st.discoverCancel = nil

			}
			st.discoverCh = nil
			st.discovering = false
			st.client = client
			st.joinName = name
			return nil

		} else {
			return err
		}

	} else {
		return errors.New("enter a host address or pick a discovered game")
	}

}

func (st *menuState) handleInput(in gameui.Input, w, h float32, g Host) menuAction {

	switch st.screen {

	case screenMain:
		rects := mainButtonRects(w, h)
		hover := -1
		for i, r := range rects {
			if r.Contains(in.MouseX, in.MouseY) == true {
				hover = i
			}
		}
		if in.Pressed(gameui.KeyUp) == true {
			st.mainSel = (st.mainSel + 5) % 6
		}
		if in.Pressed(gameui.KeyDown) == true {
			st.mainSel = (st.mainSel + 1) % 6
		}
		if hover >= 0 && (in.MouseMoved || in.Clicked) {
			st.mainSel = hover
		}
		activate := in.Pressed(gameui.KeyEnter) || in.Pressed(int(' '))
		if in.Clicked == true {
			for i, r := range rects {
				if r.Contains(in.ClickX, in.ClickY) == true {

					st.mainSel = i
					activate = true

				}
			}
		}
		if activate == true {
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
		} else {
			return actNone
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

func (st *menuState) handleHostSetup(in gameui.Input, w, h float32) menuAction {

	if in.Pressed(gameui.KeyEscape) == true {

		st.screen = screenMain
		st.status = ""
		return actNone

	}
	fields := hostFieldRects(w, h)
	start, back := hostButtonRects(w, h)
	if in.Pressed(gameui.KeyTab) == true {
		st.hostActive = (st.hostActive + 1) % len(fields)
	}
	if in.Clicked == true {
		for i, r := range fields {
			if r.Contains(in.ClickX, in.ClickY) == true {
				st.hostActive = i
			}
		}
	}
	// Only feed typed text when not interacting with a button click.
	if (in.Clicked && (start.Contains(in.ClickX, in.ClickY) || back.Contains(in.ClickX, in.ClickY))) == false {

		numeric := st.hostActive >= 2 && st.hostActive <= 6
		max_len := 24
		if numeric == true {
			max_len = 5
		}
		editField(st.hostFieldValue(st.hostActive), in, max_len, numeric)

	}
	if (in.Pressed(gameui.KeyEnter) || (in.Clicked && start.Contains(in.ClickX, in.ClickY))) == false {

		if in.Clicked && back.Contains(in.ClickX, in.ClickY) {

			st.screen = screenMain
			st.status = ""

		}
		return actNone

	} else {
		return actHostBegin
	}

}

func (st *menuState) handleJoin(in gameui.Input, w, h float32) menuAction {

	if in.Pressed(gameui.KeyEscape) == true {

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
	name_r, addr_r := joinFieldRects(w, h)
	search_r, join_r, back_r := joinButtonRects(w, h)
	rows := joinRowRects(w, h, len(st.sessions))
	if in.Pressed(gameui.KeyTab) == true {
		st.joinActive = (st.joinActive + 1) % 2
	}
	if in.Clicked == true {

		if name_r.Contains(in.ClickX, in.ClickY) == true {
			st.joinActive = 0
		}
		if addr_r.Contains(in.ClickX, in.ClickY) == true {
			st.joinActive = 1
		}

	}
	if st.joinActive == 0 {
		editField(&st.joinName, in, 20, false)
	} else {
		editField(&st.joinAddr, in, 32, false)
	}
	if in.Clicked == true {

		if search_r.Contains(in.ClickX, in.ClickY) == true {
			return actRefreshLAN
		} else if join_r.Contains(in.ClickX, in.ClickY) == true {
			return actJoinConnect
		} else {

			if back_r.Contains(in.ClickX, in.ClickY) == true {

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
				if r.Contains(in.ClickX, in.ClickY) && i < len(st.sessions) {

					st.joinAddr = st.sessions[i].Addr
					st.joinActive = 1

				}
			}

		}

	}
	if in.Pressed(gameui.KeyEnter) == false {
		return actNone
	} else {
		return actJoinConnect
	}

}

func (st *menuState) handleLobby(in gameui.Input, w, h float32) menuAction {

	is_host := st.lobbyHost && st.host != nil
	if in.Pressed(gameui.KeyEscape) == false {

		start_r, leave_r := lobbyButtonRects(w, h, is_host)
		if in.Pressed(gameui.KeyUp) || in.Pressed(gameui.KeyDown) {
			if is_host == true {
				st.lobbySel = 1 - st.lobbySel
			} else {
				st.lobbySel = 0
			}
		}
		if in.Clicked == true {

			if is_host && start_r.Contains(in.ClickX, in.ClickY) {

				st.lobbySel = 1
				return actStartHostGame

			}
			if leave_r.Contains(in.ClickX, in.ClickY) == true {
				return actLeaveLobby
			}

		}
		if is_host && st.host != nil {

			if in.Pressed(int('t')) == true {

				settings := st.host.Lobby().Settings
				if settings.TeamMode == "pvp" {
					settings.TeamMode = "coop"
				} else {
					settings.TeamMode = "pvp"
				}
				_ = st.host.SetSettings(settings)

			}
			if in.Pressed(int('b')) == true {

				settings := st.host.Lobby().Settings
				settings.AutoBalance = settings.AutoBalance == false
				_ = st.host.SetSettings(settings)

			}

		}
		if in.Pressed(gameui.KeyEnter) == true {

			if is_host && st.lobbySel == 0 {
				return actStartHostGame
			} else if is_host == false || st.lobbySel == 1 {
				return actLeaveLobby
			}

		}
		return actNone

	} else {
		return actLeaveLobby
	}

}

func (st *menuState) adjustOption(index, dir int, g Host) {

	s := g.Settings()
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
			s.Bloom = s.Bloom == false
		}

	case 7:
		if dir != 0 {
			s.FXAA = s.FXAA == false
		}

	case 8:
		if dir != 0 {
			s.Shadows = s.Shadows == false
		}

	case 9:
		if dir != 0 {
			s.SSAO = s.SSAO == false
		}

	}
	g.ApplySettings(s)
	g.PlayUISound("shared/audio/audio/ui_click", 0.35)

}

func (st *menuState) handleOptions(in gameui.Input, w, h float32, g Host) menuAction {

	if in.Pressed(gameui.KeyEscape) == true {

		st.screen = screenMain
		g.PlayUISound("shared/audio/audio/ui_back", 0.4)
		return actNone

	}
	if in.Pressed(gameui.KeyUp) == true {
		st.optionsSel = (st.optionsSel + optionRowCount - 1) % optionRowCount
	}
	if in.Pressed(gameui.KeyDown) == true {
		st.optionsSel = (st.optionsSel + 1) % optionRowCount
	}
	dir := 0
	if in.Pressed(gameui.KeyLeft) || in.Pressed(int('a')) {
		dir = -1
	}
	if in.Pressed(gameui.KeyRight) || in.Pressed(int('d')) {
		dir = 1
	}
	back := optionBackRect(w, h)
	if in.Clicked == true {

		for i := 0; i < optionRowCount; i++ {

			l, r := optionArrowRects(w, h, i)
			if l.Contains(in.ClickX, in.ClickY) == true {

				st.optionsSel = i
				dir = -1

			} else if r.Contains(in.ClickX, in.ClickY) == true {

				st.optionsSel = i
				dir = 1

			}

		}
		if back.Contains(in.ClickX, in.ClickY) == true {

			st.screen = screenMain
			g.PlayUISound("shared/audio/audio/ui_back", 0.4)
			return actNone

		}

	}
	if dir != 0 {
		st.adjustOption(st.optionsSel, dir, g)
	}
	return actNone

}

func (st *menuState) drawOptions(b *ui.Batch, w, h float32, in gameui.Input, g Host) {

	cx := w * 0.5
	panel := optionPanelRect(w, h)
	gameui.DrawPanel(b, panel.X, panel.Y, panel.W, panel.H)
	b.TextCentered(cx, panel.Y+24, 4, "OPTIONS", ui.ColorWhite)
	b.TextCentered(cx, panel.Y+70, 1.6, "CHANGES APPLY IMMEDIATELY AND ARE SAVED FOR THE NEXT RUN", ui.ColorDim)
	s := g.Settings()
	gore_names := []string{"OFF", "REDUCED", "FULL"}
	on_off := func(is_v bool) string {

		if is_v == false {
			return "OFF"
		} else {
			return "ON"
		}

	}
	values := []string{
		fmt.Sprintf("%d%%", int(s.MasterVolume*100+0.5)),
		fmt.Sprintf("%d%%", int(s.SFXVolume*100+0.5)),
		fmt.Sprintf("%d%%", int(s.AmbienceVolume*100+0.5)),
		gore_names[s.Gore],
		fmt.Sprintf("%.1fX", s.MouseSensitivity),
		fmt.Sprintf("%.2f", s.Exposure),
		on_off(s.Bloom),
		on_off(s.FXAA),
		on_off(s.Shadows),
		on_off(s.SSAO),
	}
	labels := []string{
		"MASTER VOLUME", "SFX VOLUME", "AMBIENCE VOLUME", "GORE / BLOOD EFFECTS",
		"MOUSE SENSITIVITY", "EXPOSURE", "HDR BLOOM", "FXAA", "SUN SHADOWS", "SSAO",
	}
	for i := 0; i < optionRowCount; i++ {

		y := optionRowY(w, h, i)
		selected := i == st.optionsSel
		if selected == true {

			b.Rect(panel.X+28, y-6, panel.W-56, 44, ui.RGBA(0.12, 0.26, 0.30, 0.6))
			b.Outline(panel.X+28, y-6, panel.W-56, 44, 1, ui.ColorLine)

		}
		label_color := ui.ColorWhite
		if selected == true {
			label_color = ui.ColorGold
		}
		b.Text(panel.X+48, y, 2.1, labels[i], label_color)
		l, r := optionArrowRects(w, h, i)
		gameui.DrawButton(b, l, "<", l.Contains(in.MouseX, in.MouseY), 2.6)
		gameui.DrawButton(b, r, ">", r.Contains(in.MouseX, in.MouseY), 2.6)
		b.TextCentered(cx+204, y, 2.1, values[i], ui.ColorWhite)

	}
	back := optionBackRect(w, h)
	gameui.DrawButton(b, back, "BACK", back.Contains(in.MouseX, in.MouseY), 2.5)
	b.TextCentered(cx, panel.Y+panel.H-30, 1.5, "UP/DOWN SELECT   LEFT/RIGHT OR A/D ADJUST   ESC BACK", ui.ColorDim)

}

func (st *menuState) refreshLevels(g Host) {

	if g == nil || g.Library() == nil {
		return
	}
	list, err := g.Library().List()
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

	if (st.levelSel < 0 || st.levelSel >= len(st.levels)) == false {
		return st.levels[st.levelSel], true
	} else {
		return levels.Summary{}, false
	}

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

func (st *menuState) handleLevels(in gameui.Input, w, h float32, g Host) menuAction {

	if in.Pressed(gameui.KeyEscape) == true {

		st.screen = screenMain
		st.status = ""
		return actNone

	}
	actions := levelActionRects(w, h)
	if in.Pressed(gameui.KeyUp) == true {

		st.levelSel--
		st.clampLevelScroll(w, h)

	}
	if in.Pressed(gameui.KeyDown) == true {

		st.levelSel++
		st.clampLevelScroll(w, h)

	}
	if in.Clicked == true {

		rows := levelRowRects(w, h, st.levelScroll, len(st.levels))
		for i, r := range rows {
			if r.Contains(in.ClickX, in.ClickY) == true {

				st.levelSel = st.levelScroll + i
				st.clampLevelScroll(w, h)

			}
		}
		for i, r := range actions {

			if r.Contains(in.ClickX, in.ClickY) == false {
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
	if in.Pressed(gameui.KeyEnter) == false {
		return actNone
	} else {
		return actPlayLevel
	}

}

func (st *menuState) drawLevels(b *ui.Batch, w, h float32, in gameui.Input) {

	p := levelPanelRect(w, h)
	gameui.DrawPanel(b, p.X, p.Y, p.W, p.H)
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
			hover := row.Contains(in.MouseX, in.MouseY)
			selected := idx == st.levelSel
			fill := ui.RGBA(0.07, 0.10, 0.15, 0.92)
			border := ui.RGB(0.22, 0.32, 0.40)
			if selected == true {

				fill = ui.RGBA(0.14, 0.32, 0.36, 0.96)
				border = ui.ColorLine

			} else if hover == true {
				fill = ui.RGBA(0.10, 0.18, 0.24, 0.95)
			}
			b.Rect(row.X, row.Y, row.W, row.H, fill)
			b.Outline(row.X, row.Y, row.W, row.H, 1, border)
			style_tag := ""
			if info.Style != "" {
				style_tag = "  [" + info.Style + "]"
			}
			label := fmt.Sprintf("%s  -  %s%s", info.ID, info.Name, style_tag)
			color := ui.ColorWhite
			if info.Error != "" {

				label = fmt.Sprintf("%s  -  %s  [ERROR]", info.ID, info.Name)
				color = ui.ColorRed

			}
			if selected == true {
				color = ui.ColorGold
			}
			b.Text(row.X+12, row.Y+9, 1.9, label, color)
			tag := "disk"
			if info.Embedded == true {
				tag = "embedded"
			}
			b.TextRight(row.X+row.W-12, row.Y+11, 1.4, tag, ui.ColorDim)

		}
	}
	actions := levelActionRects(w, h)
	labels := []string{"PLAY", "EDIT", "NEW LEVEL", "DUPLICATE", "RENAME", "DELETE", "BACK"}
	for i, label := range labels {

		hover := actions[i].Contains(in.MouseX, in.MouseY)
		gameui.DrawButton(b, actions[i], label, hover, 2.3)

	}
	if st.levelStatus != "" {
		b.TextCentered(w*0.5, p.Y+p.H-28, 1.7, st.levelStatus, ui.ColorGold)
	} else {
		b.TextCentered(w*0.5, p.Y+p.H-28, 1.5, "UP/DOWN OR CLICK SELECT   ENTER PLAY   ESC BACK", ui.ColorDim)
	}

}

func (st *menuState) openLevelForm(mode int, default_name string, g Host) {

	st.levelFormMode = mode
	st.levelFormActive = 0
	st.levelStatus = ""
	st.levelStyle = 0
	if default_name == "" {

		used := make(map[string]bool)
		for _, s := range st.levels {
			used[string(s.ID)] = true
		}
		for n := 1; n < 10000; n++ {

			candidate := fmt.Sprintf("level%d", n)
			if used[candidate] == false {

				default_name = candidate
				break

			}

		}

	}
	st.levelName = default_name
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

func (st *menuState) handleLevelForm(in gameui.Input, w, h float32, g Host) menuAction {

	if in.Pressed(gameui.KeyEscape) == false {

		styles := availableLevelStyles(g)
		field_count := 2
		if st.levelFormMode == 2 {
			field_count = 1
		}
		if in.Pressed(gameui.KeyTab) == true {
			st.levelFormActive = (st.levelFormActive + 1) % field_count
		}
		name_r := levelFormNameRect(w, h)
		style_r := levelFormBaseRect(w, h)
		left_r, right_r := levelFormBaseArrows(w, h)
		ok_r, cancel_r := levelFormButtonRects(w, h)
		if st.levelFormMode != 2 && in.Pressed(gameui.KeyUp) {
			st.levelFormActive = (st.levelFormActive + field_count - 1) % field_count
		}
		if st.levelFormMode != 2 && in.Pressed(gameui.KeyDown) {
			st.levelFormActive = (st.levelFormActive + 1) % field_count
		}
		if in.Clicked == true {

			if name_r.Contains(in.ClickX, in.ClickY) == true {
				st.levelFormActive = 0
			}
			if st.levelFormMode != 2 {

				if style_r.Contains(in.ClickX, in.ClickY) || left_r.Contains(in.ClickX, in.ClickY) || right_r.Contains(in.ClickX, in.ClickY) {
					st.levelFormActive = 1
				}
				if left_r.Contains(in.ClickX, in.ClickY) && len(styles) > 0 {
					st.levelStyle = (st.levelStyle + len(styles) - 1) % len(styles)
				}
				if right_r.Contains(in.ClickX, in.ClickY) && len(styles) > 0 {
					st.levelStyle = (st.levelStyle + 1) % len(styles)
				}

			}
			if ok_r.Contains(in.ClickX, in.ClickY) == true {
				return actLevelFormSubmit
			} else if cancel_r.Contains(in.ClickX, in.ClickY) == true {
				return actLevelFormCancel
			}

		}
		if st.levelFormActive == 0 {
			editField(&st.levelName, in, 48, false)
		} else if st.levelFormMode != 2 && len(styles) > 0 {

			if in.Pressed(gameui.KeyLeft) || in.Pressed(int('a')) {
				st.levelStyle = (st.levelStyle + len(styles) - 1) % len(styles)
			}
			if in.Pressed(gameui.KeyRight) || in.Pressed(int('d')) {
				st.levelStyle = (st.levelStyle + 1) % len(styles)
			}

		}
		if in.Pressed(gameui.KeyEnter) == false {
			return actNone
		} else {
			return actLevelFormSubmit
		}

	} else {
		return actLevelFormCancel
	}

}

func (st *menuState) drawLevelForm(b *ui.Batch, w, h float32, in gameui.Input, g Host) {

	p := levelFormPanelRect(w, h)
	gameui.DrawPanel(b, p.X, p.Y, p.W, p.H)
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
	name_r := levelFormNameRect(w, h)
	gameui.DrawTextField(b, name_r, "LEVEL NAME / FILE ID (LOWERCASE, DIGITS, _ OR -)", st.levelName, st.levelFormActive == 0, 2.2)
	if st.levelFormMode != 2 {

		styles := availableLevelStyles(g)
		style_r := levelFormBaseRect(w, h)
		style_label := "STYLE"
		style_value := "<no styles available>"
		if len(styles) > 0 {

			if st.levelStyle < 0 || st.levelStyle >= len(styles) {
				st.levelStyle = 0
			}
			sel := styles[st.levelStyle]
			style_value = fmt.Sprintf("%s  -  %s", sel.ID, sel.Name)

		}
		style_color := ui.ColorWhite
		border := ui.RGB(0.30, 0.36, 0.44)
		if st.levelFormActive == 1 {

			border = ui.ColorLine
			style_color = ui.ColorGold

		}
		b.Text(style_r.X+12, style_r.Y-15, 1.5, style_label, ui.ColorDim)
		b.Rect(style_r.X, style_r.Y, style_r.W, style_r.H, ui.RGBA(0.02, 0.035, 0.055, 0.96))
		b.Outline(style_r.X, style_r.Y, style_r.W, style_r.H, 2, border)
		b.Text(style_r.X+12, style_r.Y+12, 2.0, style_value, style_color)
		left_r, right_r := levelFormBaseArrows(w, h)
		gameui.DrawButton(b, left_r, "<", left_r.Contains(in.MouseX, in.MouseY), 2.4)
		gameui.DrawButton(b, right_r, ">", right_r.Contains(in.MouseX, in.MouseY), 2.4)

	}
	ok_r, cancel_r := levelFormButtonRects(w, h)
	ok_label := "CREATE"
	if st.levelFormMode == 1 {
		ok_label = "DUPLICATE"
	} else if st.levelFormMode == 2 {
		ok_label = "RENAME"
	}
	gameui.DrawButton(b, ok_r, ok_label, ok_r.Contains(in.MouseX, in.MouseY), 2.4)
	gameui.DrawButton(b, cancel_r, "CANCEL", cancel_r.Contains(in.MouseX, in.MouseY), 2.4)
	if st.levelStatus != "" {
		b.TextCentered(w*0.5, p.Y+p.H-108, 1.6, st.levelStatus, ui.ColorRed)
	}
	b.TextCentered(w*0.5, p.Y+p.H-34, 1.4, "TAB FIELD   TYPE TO EDIT   LEFT/RIGHT PICK STYLE   ENTER CONFIRM   ESC BACK", ui.ColorDim)

}

func (st *menuState) submitLevelForm(g Host) error {

	name := strings.TrimSpace(st.levelName)
	if levels.ValidLevelName(name) == true {

		newID := levels.LevelID(name)
		if st.levelFormMode == 2 {

			sel, ok := st.selectedLevel()
			if ok == false {
				return errors.New("no level selected")
			} else if string(sel.ID) == name {
				return nil
			} else {

				for _, existing := range st.levels {
					if existing.ID == newID {
						return fmt.Errorf("menu.menuState.SubmitLevelForm: Level %q already exists", name)
					}
				}
				if err := g.Library().Rename(sel.ID, newID); err == nil {

					st.refreshLevels(g)
					for i, s := range st.levels {
						if s.ID == newID {

							st.levelSel = i
							break

						}
					}
					st.levelStatus = "RENAMED TO " + name
					return nil

				} else {
					return err
				}

			}

		}
		for _, existing := range st.levels {
			if existing.ID == newID {
				return fmt.Errorf("menu.menuState.SubmitLevelForm: Level %q already exists", name)
			}
		}
		styles := availableLevelStyles(g)
		if len(styles) != 0 {

			if st.levelStyle < 0 || st.levelStyle >= len(styles) {
				st.levelStyle = 0
			}
			chosen := styles[st.levelStyle]
			var out *levels.Level
			if st.levelFormMode == 1 {

				sel, ok := st.selectedLevel()
				if (ok == false || sel.Error != "") == false {

					base, _, err := g.Library().Load(sel.ID)
					if err == nil {

						data, err := levels.Marshal(base)
						if err == nil {

							var copy_lvl levels.Level
							if err := json.Unmarshal(data, &copy_lvl); err == nil {

								out = &copy_lvl
								out.ID = newID
								out.Name = name
								out.Style = string(chosen.ID)
								if out.Rules == nil {
									out.Rules = &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession}
								}

							} else {
								return err
							}

						} else {
							return err
						}

					} else {
						return fmt.Errorf("menu.menuState.SubmitLevelForm: Base level %q: %w", sel.ID, err)
					}

				} else {
					return errors.New("pick a valid base level to duplicate")
				}

			} else {
				out = blankLevelForStyle(newID, name, string(chosen.ID))
			}
			if err := g.Library().Save(out); err == nil {

				st.refreshLevels(g)
				for i, s := range st.levels {
					if s.ID == newID {

						st.levelSel = i
						break

					}
				}
				st.levelStatus = "CREATED " + name + " IN STYLE " + string(chosen.ID)
				return nil

			} else {
				return err
			}

		} else {
			return errors.New("no styles available")
		}

	} else {
		return errors.New("name must use lowercase letters, digits, underscore or hyphen")
	}

}

func (st *menuState) playSelectedLevel(g Host) (quit bool, err error) {

	sel, ok := st.selectedLevel()
	if ok == false {

		st.levelStatus = "NO LEVEL SELECTED"
		return false, nil

	}
	if sel.Error != "" {

		st.levelStatus = sel.Error
		return false, nil

	}
	if _, _, load_err := g.Library().Load(sel.ID); load_err != nil {

		st.levelStatus = load_err.Error()
		return false, nil

	}
	_, quit, err = g.PlayArena(sel.ID)
	if err == nil {
		if quit == true {
			return true, nil
		} else {
			return false, nil
		}
	} else {
		return false, err
	}

}

func (st *menuState) drawMain(b *ui.Batch, w, h float32, in gameui.Input) {

	cx := w * 0.5
	b.TextCentered(cx, h*0.13, 8, "GOKEEN", ui.ColorWhite)
	b.TextCentered(cx, h*0.13+84, 2, "PRACTICE ARENA  /  KEENS VS ALIENS  /  LAN SKIRMISH", ui.ColorLine)
	rects := mainButtonRects(w, h)
	labels := []string{"SOLO PRACTICE", "LEVELS / EDITOR", "HOST LAN GAME", "JOIN LAN GAME", "OPTIONS", "QUIT"}
	for i, label := range labels {

		hovered := i == st.mainSel || rects[i].Contains(in.MouseX, in.MouseY)
		scale := float32(3)
		if hovered == true {
			scale = 3.2
		}
		gameui.DrawButton(b, rects[i], label, hovered, scale)

	}
	if st.status != "" {

		msg_w := ui.TextWidth(st.status, 2) + 36
		if msg_w > w-80 {
			msg_w = w - 80
		}
		b.Rect(cx-msg_w*0.5, h-112, msg_w, 44, ui.RGBA(0.02, 0.03, 0.05, 0.8))
		b.TextCentered(cx, h-103, 2, st.status, ui.ColorGold)

	}
	b.TextCentered(cx, h-42, 1.6, "W/A/S/D MOVE   MOUSE AIM   F/LMB FIRE   R RELOAD   SPACE JUMP   ESC MENU", ui.ColorDim)
	b.TextRight(w-30, h-42, 1.6, "GOKEEN", ui.RGB(0.24, 0.34, 0.42))

}

func (st *menuState) drawHostSetup(b *ui.Batch, w, h float32, in gameui.Input) {

	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(650)
	gameui.DrawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	b.TextCentered(cx, cy-ph*0.5+24, 4, "HOST LAN GAME", ui.ColorWhite)
	b.TextCentered(cx, cy-ph*0.5+70, 1.6, "PLAYERS ON YOUR LAN CAN FIND THIS GAME IN THE JOIN MENU", ui.ColorDim)
	fields := hostFieldRects(w, h)
	labels := []string{"PLAYER NAME", "SERVER NAME", "PORT", "MAX HUMANS (INCLUDING YOU)", "YORP BOTS", "GARG BOTS", "SCORE LIMIT (0 = ENDLESS)", "LEVEL ID (E.G. ARENA)"}
	for i, r := range fields {
		gameui.DrawTextField(b, r, labels[i], *st.hostFieldValue(i), i == st.hostActive, 2.2)
	}
	start, back := hostButtonRects(w, h)
	gameui.DrawButton(b, start, "START HOSTING", start.Contains(in.MouseX, in.MouseY), 2.5)
	gameui.DrawButton(b, back, "BACK", back.Contains(in.MouseX, in.MouseY), 2.5)
	if st.status != "" {
		b.TextCentered(cx, cy+ph*0.5-66, 2, st.status, ui.ColorRed)
	}
	b.TextCentered(cx, cy+ph*0.5-30, 1.5, "TAB NEXT FIELD   ENTER START   ESC BACK", ui.ColorDim)

}

func (st *menuState) drawJoin(b *ui.Batch, w, h float32, in gameui.Input) {

	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(600)
	gameui.DrawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	b.TextCentered(cx, cy-ph*0.5+20, 4, "JOIN LAN GAME", ui.ColorWhite)
	name_r, addr_r := joinFieldRects(w, h)
	gameui.DrawTextField(b, name_r, "PLAYER NAME", st.joinName, st.joinActive == 0, 2.2)
	gameui.DrawTextField(b, addr_r, "HOST ADDRESS (IP:PORT)", st.joinAddr, st.joinActive == 1, 2.2)
	search_r, join_r, back_r := joinButtonRects(w, h)
	gameui.DrawButton(b, search_r, "SEARCH LAN", search_r.Contains(in.MouseX, in.MouseY), 2.3)
	gameui.DrawButton(b, join_r, "JOIN", join_r.Contains(in.MouseX, in.MouseY), 2.3)
	gameui.DrawButton(b, back_r, "BACK", back_r.Contains(in.MouseX, in.MouseY), 2.3)
	list := joinListRect(w, h)
	b.Rect(list.X, list.Y, list.W, list.H, ui.RGBA(0.015, 0.025, 0.04, 0.9))
	b.Outline(list.X, list.Y, list.W, list.H, 2, ui.RGB(0.20, 0.30, 0.38))
	b.Text(list.X+16, list.Y+12, 2.2, "LAN GAMES", ui.ColorDim)
	if st.discovering == true {
		b.TextRight(list.X+list.W-16, list.Y+12, 2.0, "SEARCHING...", ui.ColorGold)
	} else {
		b.TextRight(list.X+list.W-16, list.Y+12, 2.0, fmt.Sprintf("%d FOUND", len(st.sessions)), ui.ColorDim)
	}
	rows := joinRowRects(w, h, len(st.sessions))
	if len(st.sessions) == 0 {

		msg := "NO GAMES FOUND YET"
		if st.discovering == true {
			msg = "LISTENING FOR LAN BEACONS..."
		}
		b.TextCentered(cx, list.Y+list.H*0.5, 2.2, msg, ui.ColorDim)

	} else {
		for i, row := range rows {

			info := st.sessions[i]
			hover := row.Contains(in.MouseX, in.MouseY)
			fill := ui.RGBA(0.07, 0.10, 0.15, 0.92)
			if hover == true {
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

func (st *menuState) drawLobby(b *ui.Batch, w, h float32, in gameui.Input) {

	cx, cy := w*0.5, h*0.5
	pw, ph := float32(760), float32(600)
	gameui.DrawPanel(b, cx-pw*0.5, cy-ph*0.5, pw, ph)
	var lobby netplay.LobbyState
	is_host := st.lobbyHost && st.host != nil
	if is_host == true {
		lobby = st.host.Lobby()
	} else if st.client != nil {
		lobby = st.client.Lobby()
	}
	b.TextCentered(cx, cy-ph*0.5+22, 4, "LOBBY", ui.ColorWhite)
	b.TextCentered(cx, cy-ph*0.5+68, 2.2, lobby.ServerName, ui.ColorLine)
	addr_text := "HOST: " + strings.TrimSpace(st.joinAddr)
	if is_host == true {
		addr_text = "LAN ADDRESS: " + shareAddress(lobby.Port)
	} else if st.client != nil {
		addr_text = "CONNECTED TO: " + st.client.HostAddr()
	}
	b.TextCentered(cx, cy-ph*0.5+100, 1.6, addr_text, ui.ColorDim)

	// Roster panel.
	rx, ry, rw, rh := cx-330, cy-108, float32(380), float32(250)
	b.Rect(rx, ry, rw, rh, ui.RGBA(0.02, 0.035, 0.055, 0.9))
	b.Outline(rx, ry, rw, rh, 2, ui.RGB(0.20, 0.30, 0.38))
	b.Text(rx+16, ry+12, 2.2, fmt.Sprintf("PLAYERS  %d/%d", lobby.HumanCount(), lobby.MaxPlayers), ui.ColorDim)
	for i, p := range lobby.Players {

		if i >= 6 {
			break
		}
		y := ry + 52 + float32(i)*34
		tag := ""
		if p.IsHost == true {
			tag = "  [HOST]"
		}
		if p.Connected == false {
			tag += "  [OFFLINE]"
		}
		team_tag := "KEEN"
		if p.Team == "alien" {
			team_tag = "ALIEN"
		}
		line := fmt.Sprintf("%d   %s  [%s]%s", p.Slot+1, p.Name, team_tag, tag)
		color := ui.ColorWhite
		if p.Connected == false {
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
	team_mode := strings.ToUpper(lobby.Settings.TeamMode)
	if team_mode == "" {
		team_mode = "COOP"
	}
	auto_text := "OFF"
	if lobby.Settings.AutoBalance == true {
		auto_text = "ON"
	}
	lines := []string{
		"MAP   " + strings.ToUpper(lobby.Level),
		"TEAMS   " + team_mode + "  AUTO " + auto_text,
		"BOTS    ALIENS",
		fmt.Sprintf("YORPS   %d", lobby.Settings.YorpCount),
		fmt.Sprintf("GARGS   %d", lobby.Settings.GargCount),
		"SCORE   " + limit,
	}
	for i, line := range lines {
		b.Text(sx+20, sy+52+float32(i)*30, 2.0, line, ui.ColorWhite)
	}

	start_r, leave_r := lobbyButtonRects(w, h, is_host)
	if is_host == true {

		gameui.DrawButton(b, start_r, "START GAME", st.lobbySel == 0 || start_r.Contains(in.MouseX, in.MouseY), 2.5)
		gameui.DrawButton(b, leave_r, "LEAVE LOBBY", st.lobbySel == 1 || leave_r.Contains(in.MouseX, in.MouseY), 2.5)

	} else {

		_ = start_r
		gameui.DrawButton(b, leave_r, "LEAVE LOBBY", true, 2.5)
		b.TextCentered(cx, cy+168, 2.0, "WAITING FOR THE HOST TO START THE GAME...", ui.ColorGold)

	}
	if is_host == true {
		b.TextCentered(cx, cy+162, 1.5, "T TEAM MODE (COOP/PVP)   B AUTO-BALANCE   HOST TEAM CONTROLS", ui.ColorDim)
	}
	if st.status != "" {
		b.TextCentered(cx, cy+ph*0.5-30, 1.8, st.status, ui.ColorRed)
	} else {
		b.TextCentered(cx, cy+ph*0.5-28, 1.5, "ESC LEAVES THE LOBBY", ui.ColorDim)
	}

}
