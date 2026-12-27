package arena

import "gokeen/assets"
import "gokeen/engine/audio"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/campaign"
import "gokeen/game/presentation/ui"
import "gokeen/game/settings"
import "gokeen/levels"
import "os"

// Host supplies application services to the reusable arena scenes without
// tying them to game/shell globals.
type Host interface {
	Store() *assets.Store
	Renderer() *vulkan.Renderer
	Window() *sdl2.Window
	Library() *levels.Library
	Signals() <-chan os.Signal
	Audio() *audio.Mixer
	Settings() settings.Settings
	Campaign() *campaign.State

	BotCounts() (yorps, gargs, vorticons int)
	MenuMode() bool
	InPlaytest() bool
	SetInPlaytest(bool)
	AdvanceFrame() bool

	PollUIInput() (ui.Input, error)
	UIMouse() (float32, float32)
	SetUIMouse(x, y float32)

	SetLastMenuMessage(string)
	TakeLastMenuMessage() string
	SetPendingSpawn(string)
	TakePendingSpawn() string
}

const MenuSentinel = "\x00menu"
