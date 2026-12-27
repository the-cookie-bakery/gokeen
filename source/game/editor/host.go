package editor

import "os"
import "gokeen/assets"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"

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

// PlaytestEvent reports a control transition from a live playtest session.
type PlaytestEvent struct {
	ToggleEdit bool
	Stop       bool
	Message    string
}

// PlaytestSession is a live in-process playtest scene driven by the editor's
// engine/runtime loop without blocking editor editing.
type PlaytestSession interface {
	Step(dt float32) error

	Render(alpha float32, frame_dt float32) error

	Poll() (PlaytestEvent, error)

	ApplyLevel(level *levels.Level) error

	SetEditing(editing bool)

	Close() error
}
