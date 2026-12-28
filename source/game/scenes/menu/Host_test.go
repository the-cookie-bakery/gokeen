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
import "testing"

type menuSmokeHost struct {
	input gameui.Input
}

func TestMenuScaledClick(t *testing.T) {

	for _, size := range [][2]int{{640, 480}, {1280, 720}, {2560, 1080}} {

		host := &menuSmokeHost{input: gameui.Input{
			Width: size[0], Height: size[1], Clicked: true,
			ClickX: float32(size[0]) / 2, ClickY: float32(size[1]) * .68,
		}}
		session := &menuSession{host: host, state: newMenuState()}
		driver := menuDriver{session: session}
		if quit, err := driver.Poll(); err != nil || quit || session.state.screen != screenOptions {
			t.Fatalf("options hit test at %v: screen %v, quit %v, err %v", size, session.state.screen, quit, err)
		}

	}

}

func (h *menuSmokeHost) Library() *levels.Library           { return nil }
func (h *menuSmokeHost) Store() *assets.Store               { return nil }
func (h *menuSmokeHost) Window() *sdl2.Window               { return nil }
func (h *menuSmokeHost) Renderer() *vulkan.Renderer         { return nil }
func (h *menuSmokeHost) Signals() <-chan os.Signal          { return nil }
func (h *menuSmokeHost) Settings() settings.Settings        { return settings.Default() }
func (h *menuSmokeHost) ApplySettings(settings.Settings)    {}
func (h *menuSmokeHost) PlayUISound(string, float32)        {}
func (h *menuSmokeHost) PollUIInput() (gameui.Input, error) { return h.input, nil }
func (h *menuSmokeHost) PlayArena(levels.LevelID) (string, bool, error) {
	return "", true, nil
}
func (h *menuSmokeHost) PlayCourse(levels.LevelID, *campaign.State) (bool, error) {
	return false, nil
}
func (h *menuSmokeHost) PlayArenaHost(levels.LevelID, *netplay.Host, []session.PlayerConfig) (string, bool, error) {
	return "", true, nil
}
func (h *menuSmokeHost) PlayArenaClient(*netplay.Client) (string, bool, error) {
	return "", true, nil
}
func (h *menuSmokeHost) EditLevel(levels.LevelID) (bool, error) { return false, nil }
func (h *menuSmokeHost) TakeLastMenuMessage() string            { return "" }

func TestMenuScene_ActionTransitionsSmoke(t *testing.T) {

	host := &menuSmokeHost{}
	session := &menuSession{host: host, state: newMenuState()}
	steps := []struct {
		action menuAction
		screen menuScreen
	}{
		{actOpenHostSetup, screenHostSetup},
		{actOpenJoin, screenJoin},
		{actOpenOptions, screenOptions},
		{actOpenLevels, screenLevels},
		{actLevelFormCancel, screenLevels},
	}
	for _, step := range steps {

		quit, err := session.handleAction(step.action, 1024, 768)
		if err != nil {

			t.Fatalf("action %v failed: %v", step.action, err)
		}

		if quit == true {

			t.Fatalf("action %v unexpectedly quit the application", step.action)
		}

		if session.state.screen != step.screen {

			t.Fatalf("action %v screen = %v, want %v", step.action, session.state.screen, step.screen)
		}

	}

	quit, err := session.handleAction(actSolo, 1024, 768)
	if err != nil || quit == false {

		t.Fatalf("solo action quit=%v err=%v", quit, err)
	}

	host.input = gameui.Input{Quit: true}
	driver := &menuDriver{session: session}
	quit, err = driver.Poll()
	if err != nil || quit == false {

		t.Fatalf("menu quit poll quit=%v err=%v", quit, err)
	}

}
