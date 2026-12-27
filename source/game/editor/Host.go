package editor

import "gokeen/assets"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"
import "os"

// Host supplies the runtime services and live-playtest callback used by the
// editor. Both gokeen and gokeen-editor can implement it on top of the shared
// engine runtime stack.
type Host interface {
	Library() *levels.Library

	Store() *assets.Store

	Renderer() *vulkan.Renderer

	Window() *sdl2.Window

	Signals() <-chan os.Signal

	MouseSensitivity() float32

	PollUIInput() (UIInput, error)

	StartPlaytest(level *levels.Level) (PlaytestSession, error)

	AdvanceFrame() bool
}
