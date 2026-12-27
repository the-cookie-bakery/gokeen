package shell

import "gokeen/assets"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/editor"
import arenaScene "gokeen/game/scenes/arena"
import "gokeen/levels"
import "os"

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
	if err == nil {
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
	} else {
		return editor.UIInput{}, err
	}

}

func (h editorHost) StartPlaytest(level *levels.Level) (editor.PlaytestSession, error) {
	return arenaScene.NewPlaytest(h.runtime, level)
}

func (h editorHost) AdvanceFrame() bool {
	return h.runtime.AdvanceFrame()
}
