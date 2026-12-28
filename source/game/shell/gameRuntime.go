package shell

import "gokeen/assets"
import "gokeen/engine/audio"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/campaign"
import "gokeen/game/editor"
import "gokeen/game/netplay"
import arenaAudio "gokeen/game/presentation/arena"
import gameui "gokeen/game/presentation/ui"
import arenaScene "gokeen/game/scenes/arena"
import "gokeen/game/session"
import "gokeen/game/settings"
import "gokeen/levels"
import "os"

func (g *gameRuntime) Store() *assets.Store { return g.store }

func (g *gameRuntime) Renderer() *vulkan.Renderer { return g.renderer }

func (g *gameRuntime) Window() *sdl2.Window { return g.window }

func (g *gameRuntime) Library() *levels.Library { return g.library }

func (g *gameRuntime) Signals() <-chan os.Signal { return g.signals }

func (g *gameRuntime) Audio() *audio.Mixer { return g.audio }

func (g *gameRuntime) Settings() settings.Settings { return g.settings }

func (g *gameRuntime) Campaign() *campaign.State { return g.campaign }

func (g *gameRuntime) BotCounts() (int, int) {
	return g.cfg.YorpCount, g.cfg.GargCount
}

func (g *gameRuntime) MenuMode() bool { return g.cfg.Menu }

func (g *gameRuntime) InPlaytest() bool { return g.inPlaytest }

func (g *gameRuntime) SetInPlaytest(is_v bool) { g.inPlaytest = is_v }

func (g *gameRuntime) UIMouse() (float32, float32) { return g.uiMouseX, g.uiMouseY }

func (g *gameRuntime) SetUIMouse(x, y float32) { g.uiMouseX, g.uiMouseY = x, y }

func (g *gameRuntime) SetLastMenuMessage(msg string) { g.lastMenuMessage = msg }

func (g *gameRuntime) TakeLastMenuMessage() string {

	msg := g.lastMenuMessage
	g.lastMenuMessage = ""
	return msg

}

func (g *gameRuntime) SetPendingSpawn(spawn string) { g.pendingSpawn = spawn }

func (g *gameRuntime) TakePendingSpawn() string {

	spawn := g.pendingSpawn
	g.pendingSpawn = ""
	return spawn

}

// AdvanceFrame increments the smoke-test frame counter and reports whether the
// configured frame budget has been reached.
func (g *gameRuntime) AdvanceFrame() bool {

	g.frameCount++
	return g.cfg.Frames > 0 && g.frameCount >= g.cfg.Frames

}

// PlayUISound plays an immediate-mode UI sound cue.
func (g *gameRuntime) PlayUISound(id string, volume float32) {
	arenaAudio.PlayUI(g.audio, id, volume)
}

// ApplySettings applies and persists user settings.
func (g *gameRuntime) ApplySettings(value settings.Settings) {

	g.settings = value.Clamp()
	if g.audio != nil {
		g.audio.SetVolumes(g.settings.MasterVolume, g.settings.SFXVolume, 0.85, g.settings.AmbienceVolume)
	}
	if g.renderer != nil {

		g.renderer.SetPostSettings(g.settings.Exposure, g.settings.Bloom, g.settings.FXAA)
		g.renderer.SetShadowsEnabled(g.settings.Shadows)
		g.renderer.SetSSAOEnabled(g.settings.SSAO)

	}
	saveSettings(g.settings)

}

func (g *gameRuntime) PlayArena(id levels.LevelID) (string, bool, error) {
	return arenaScene.Play(g, id)
}

// Only an explicit campaign launch may modify the saved campaign.
func (g *gameRuntime) PlayCourse(id levels.LevelID, state *campaign.State) (bool, error) {

	g.campaign = state
	defer func() { g.campaign = nil }()
	return arenaScene.PlayCourse(g, id)

}

func (g *gameRuntime) PlayArenaHost(id levels.LevelID, host_net *netplay.Host, players []session.PlayerConfig) (string, bool, error) {
	return arenaScene.PlayHost(g, id, host_net, players)
}

func (g *gameRuntime) PlayArenaClient(client *netplay.Client) (string, bool, error) {
	return arenaScene.PlayClient(g, client)
}

func (g *gameRuntime) EditLevel(id levels.LevelID) (bool, error) {

	_, quit, err := editor.Run(editorHost{runtime: g}, id)
	return quit, err

}

// gameRuntime is the shell's shared service wiring. Gameplay and UI behavior
// live in presentation/scenes packages; methods here adapt the runtime to
// those package Host interfaces.
type gameRuntime struct {
	window          *sdl2.Window
	renderer        *vulkan.Renderer
	store           *assets.Store
	pack            *assets.Pack
	cfg             Config
	frameCount      int
	signals         chan os.Signal
	uiMouseX        float32
	uiMouseY        float32
	lastMenuMessage string
	audio           *audio.Mixer
	settings        settings.Settings
	library         *levels.Library
	pendingSpawn    string
	inPlaytest      bool
	campaign        *campaign.State
}

// pollUIInput consumes SDL events for a menu or overlay frame.
func (g *gameRuntime) pollUIInput() (gameui.Input, error) {

	w, h := g.renderer.Extent()
	in := gameui.Input{MouseX: g.uiMouseX, MouseY: g.uiMouseY, Width: w, Height: h}
	for {

		ev, ok := g.window.Poll()
		if ok == false {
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

				if err := g.renderer.Resize(ev.Width, ev.Height); err == nil {
					in.Width, in.Height = ev.Width, ev.Height
				} else {
					return in, err
				}

			}

		}

	}
	in.MouseX, in.MouseY = g.uiMouseX, g.uiMouseY
	return in, nil

}

func (g *gameRuntime) PollUIInput() (gameui.Input, error) {
	return g.pollUIInput()
}
