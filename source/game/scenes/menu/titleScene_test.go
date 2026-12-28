package menu

import "gokeen/assets"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/netplay"
import "gokeen/levels"
import "fmt"
import "os"
import "testing"

type captureHost struct {
	menuSmokeHost
	store    *assets.Store
	renderer *vulkan.Renderer
}

func (h *captureHost) Store() *assets.Store       { return h.store }
func (h *captureHost) Renderer() *vulkan.Renderer { return h.renderer }

func TestTitleCapture(t *testing.T) {

	dir := os.Getenv("GOKEEN_MENU_CAPTURE")
	if dir == "" {
		t.Skip("set GOKEEN_MENU_CAPTURE to an output directory for Vulkan captures")
	}
	pack, err := assets.LoadEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	store, err := assets.NewStore(pack)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{1280, 720}, {640, 480}, {1920, 1080}, {2560, 1080}, {1024, 768}} {

		r, err := vulkan.NewHeadless(size[0], size[1])
		if err != nil {
			t.Fatal(err)
		}
		host := &captureHost{store: store, renderer: r}
		host.input.Width, host.input.Height = size[0], size[1]
		s := &menuSession{host: host, state: newMenuState()}
		s.state.levels = []levels.Summary{
			{ID: "arena", Name: "Practice Arena", Style: "arena", Embedded: true},
			{ID: "vorticon_elder_test", Name: "Vorticon Elder - Mountain pass and underground caverns", Style: "keen1"},
		}
		s.state.sessions = []netplay.DiscoveryInfo{{
			Addr:            "192.168.10.112:27115",
			DiscoveryBeacon: netplay.DiscoveryBeacon{ServerName: "A very long server name with spaces", HostName: "A long host name", Humans: 2, MaxPlayers: 8},
		}}
		driver := menuDriver{session: s}
		if _, err := driver.Poll(); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 25; i++ {

			if err := s.Render(0, .08); err != nil {
				t.Fatal(err)
			}
			if size[0] == 1280 && (i == 9 || i == 19) {

				if err := r.Frame(); err != nil {
					t.Fatal(err)
				}
				if err := r.SavePNG(fmt.Sprintf("%s/watch-%d.png", dir, i)); err != nil {
					t.Fatal(err)
				}

			}

		}
		for _, screen := range []menuScreen{screenMain, screenHostSetup, screenOptions, screenJoin, screenLobby, screenLevelForm, screenLevels} {

			s.state.screen = screen
			if err := s.Render(0, .02); err != nil {
				t.Fatal(err)
			}
			if err := r.Frame(); err != nil {
				t.Fatal(err)
			}
			if err := r.SavePNG(fmt.Sprintf("%s/menu-%d-%d.png", dir, size[0], screen)); err != nil {
				t.Fatal(err)
			}

		}
		r.Destroy()

	}

}
