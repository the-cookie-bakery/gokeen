package shell

import (
	"os"

	"gokeen/assets"
	"gokeen/engine/audio"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/campaign"
	"gokeen/game/editor"
	"gokeen/game/netplay"
	arenaAudio "gokeen/game/presentation/arena"
	arenaScene "gokeen/game/scenes/arena"
	"gokeen/game/session"
	"gokeen/game/settings"
	"gokeen/levels"
)

// Shared service accessors.

func (g *gameRuntime) Store() *assets.Store        { return g.store }
func (g *gameRuntime) Renderer() *vulkan.Renderer  { return g.renderer }
func (g *gameRuntime) Window() *sdl2.Window        { return g.window }
func (g *gameRuntime) Library() *levels.Library    { return g.library }
func (g *gameRuntime) Signals() <-chan os.Signal   { return g.signals }
func (g *gameRuntime) Audio() *audio.Mixer         { return g.audio }
func (g *gameRuntime) Settings() settings.Settings { return g.settings }
func (g *gameRuntime) Campaign() *campaign.State   { return g.campaign }
func (g *gameRuntime) BotCounts() (int, int, int) {
	return g.cfg.YorpCount, g.cfg.GargCount, g.cfg.VorticonCount
}
func (g *gameRuntime) MenuMode() bool                { return g.cfg.Menu }
func (g *gameRuntime) InPlaytest() bool              { return g.inPlaytest }
func (g *gameRuntime) SetInPlaytest(v bool)          { g.inPlaytest = v }
func (g *gameRuntime) UIMouse() (float32, float32)   { return g.uiMouseX, g.uiMouseY }
func (g *gameRuntime) SetUIMouse(x, y float32)       { g.uiMouseX, g.uiMouseY = x, y }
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

// Scene entry points used by the menu host.

func (g *gameRuntime) PlayArena(id levels.LevelID) (string, bool, error) {
	return arenaScene.Play(g, id)
}

func (g *gameRuntime) PlayArenaHost(id levels.LevelID, hostNet *netplay.Host, players []session.PlayerConfig) (string, bool, error) {
	return arenaScene.PlayHost(g, id, hostNet, players)
}

func (g *gameRuntime) PlayArenaClient(client *netplay.Client) (string, bool, error) {
	return arenaScene.PlayClient(g, client)
}

func (g *gameRuntime) EditLevel(id levels.LevelID) (bool, error) {
	_, quit, err := editor.Run(editorHost{runtime: g}, id)
	return quit, err
}

var _ arenaScene.Host = (*gameRuntime)(nil)
