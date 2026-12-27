package menu

import "gokeen/engine/runtime"
import "time"

// Run is the main menu/lobby scene. Solo and LAN sessions run blockingly
// inside its input driver and return here when finished.
func Run(host Host) error {

	host.Window().ReleaseMouse()
	host.Window().SetCursorVisible(true)
	host.Window().SetTitle("GoKeen")
	menu_session := &menuSession{host: host, state: newMenuState()}
	defer menu_session.state.cleanup()
	config := runtime.DefaultConfig()
	config.FixedStep = 1.0 / 60.0
	config.FrameLimit = 8 * time.Millisecond
	rt := runtime.NewRuntime(config, &menuDriver{session: menu_session})
	rt.SetScene(menu_session)
	return rt.Run()

}
