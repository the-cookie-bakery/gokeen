package menu

import (
	"os"

	"gokeen/assets"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/netplay"
	gameui "gokeen/game/presentation/ui"
	"gokeen/game/session"
	"gokeen/game/settings"
	"gokeen/levels"
)

// Host supplies application services to the reusable menu scene.
type Host interface {
	Library() *levels.Library
	Store() *assets.Store
	Window() *sdl2.Window
	Renderer() *vulkan.Renderer
	Signals() <-chan os.Signal
	Settings() settings.Settings
	ApplySettings(settings.Settings)
	PlayUISound(id string, volume float32)
	PollUIInput() (gameui.Input, error)

	PlayArena(levelID levels.LevelID) (next string, quit bool, err error)
	PlayArenaHost(levelID levels.LevelID, host *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error)
	PlayArenaClient(client *netplay.Client) (next string, quit bool, err error)
	EditLevel(levelID levels.LevelID) (quit bool, err error)

	TakeLastMenuMessage() string
}
