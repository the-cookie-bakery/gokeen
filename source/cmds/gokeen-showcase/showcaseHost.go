package main

import "gokeen/assets"
import "gokeen/engine/audio"
import "gokeen/engine/platforms/sdl2"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/campaign"
import gameui "gokeen/game/presentation/ui"
import "gokeen/game/settings"
import "gokeen/levels"
import "os"

type showcaseHost struct {
	store    *assets.Store
	renderer *vulkan.Renderer
	library  *levels.Library
}

func (h *showcaseHost) Store() *assets.Store { return h.store }

func (h *showcaseHost) Renderer() *vulkan.Renderer { return h.renderer }

func (h *showcaseHost) Window() *sdl2.Window { return nil }

func (h *showcaseHost) Library() *levels.Library { return h.library }

func (h *showcaseHost) Signals() <-chan os.Signal { return nil }

func (h *showcaseHost) Audio() *audio.Mixer { return nil }

func (h *showcaseHost) Settings() settings.Settings { return settings.Default() }

func (h *showcaseHost) Campaign() *campaign.State { return nil }

func (h *showcaseHost) BotCounts() (int, int, int) { return 0, 0, 0 }

func (h *showcaseHost) MenuMode() bool { return false }

func (h *showcaseHost) InPlaytest() bool { return false }

func (h *showcaseHost) SetInPlaytest(bool) {}

func (h *showcaseHost) AdvanceFrame() bool { return false }

func (h *showcaseHost) PollUIInput() (gameui.Input, error) { return gameui.Input{}, nil }

func (h *showcaseHost) UIMouse() (float32, float32) { return 0, 0 }

func (h *showcaseHost) SetUIMouse(float32, float32) {}

func (h *showcaseHost) SetLastMenuMessage(string) {}

func (h *showcaseHost) TakeLastMenuMessage() string { return "" }

func (h *showcaseHost) SetPendingSpawn(string) {}

func (h *showcaseHost) TakePendingSpawn() string { return "" }
