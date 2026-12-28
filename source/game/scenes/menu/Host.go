package menu

import "gokeen/assets"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/campaign"
import "gokeen/game/netplay"
import gameui "gokeen/game/presentation/ui"
import "gokeen/game/session"
import "gokeen/game/settings"
import "gokeen/levels"
import "os"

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
	PlayCourse(levelID levels.LevelID, state *campaign.State) (bool, error)
	PlayArenaHost(levelID levels.LevelID, host *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error)
	PlayArenaClient(client *netplay.Client) (next string, quit bool, err error)
	EditLevel(levelID levels.LevelID) (quit bool, err error)

	TakeLastMenuMessage() string
}
