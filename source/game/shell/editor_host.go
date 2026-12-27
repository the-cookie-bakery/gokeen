package shell

import (
	"os"

	"gokeen/assets"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/editor"
	arenaScene "gokeen/game/scenes/arena"
	"gokeen/levels"
)

// editorHost adapts the shared game runtime to the editor Host contract.
type editorHost struct {
	runtime *gameRuntime
}

func (h editorHost) Library() *levels.Library { return h.runtime.library }

func (h editorHost) Store() *assets.Store { return h.runtime.store }

func (h editorHost) Renderer() *vulkan.Renderer { return h.runtime.renderer }

func (h editorHost) Window() *sdl2.Window { return h.runtime.window }

func (h editorHost) Signals() <-chan os.Signal { return h.runtime.signals }

func (h editorHost) MouseSensitivity() float32 { return h.runtime.settings.MouseSensitivity }

func (h editorHost) PollUIInput() (editor.UIInput, error) {
	in, err := h.runtime.PollUIInput()
	if err != nil {
		return editor.UIInput{}, err
	}
	return editor.UIInput{
		MouseX:     in.MouseX,
		MouseY:     in.MouseY,
		ClickX:     in.ClickX,
		ClickY:     in.ClickY,
		Clicked:    in.Clicked,
		MouseMoved: in.MouseMoved,
		Keys:       append([]int(nil), in.Keys...),
		Text:       in.Text,
		Quit:       in.Quit,
		Width:      in.Width,
		Height:     in.Height,
	}, nil
}

func (h editorHost) StartPlaytest(level *levels.Level) (editor.PlaytestSession, error) {
	return arenaScene.NewPlaytest(h.runtime, level)
}

func (h editorHost) AdvanceFrame() bool {
	return h.runtime.AdvanceFrame()
}
