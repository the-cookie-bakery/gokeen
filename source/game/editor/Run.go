package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/runtime"
import "gokeen/game/presentation"
import "gokeen/levels"
import "fmt"
import "time"

// Run opens the level editor scene on the shared engine runtime.
func Run(host Host, id levels.LevelID) (string, bool, error) {

	level, _, err := host.Library().Load(id)
	if err == nil {
		if ships, err := presentation.UploadLevelScene(host.Renderer(), host.Store(), level); err == nil {

			yaw, pitch := float32(0), float32(-0.15)
			if level.Rules != nil {

				yaw = level.Spawn.Rotation[1] * maths.DegToRad
				pitch = level.Spawn.Rotation[0] * maths.DegToRad
				if pitch == 0 {

					pitch = -0.15
				}

			}

			ed := &editorState{
				lib:          host.Library(),
				level:        level,
				selected:     -1,
				selectedTile: -1,
				placeDist:    8,
				cam: camera{
					position: level.Spawn.Position.Vector().Add(maths.V3(0, 2.5, 0)),
					yaw:      yaw,
					pitch:    pitch,
					speed:    12,
				},
				showHelp: true,
				status:   fmt.Sprintf("EDITING %s", level.ID),
			}
			session := &editorSession{
				ships:   ships,
				host:    host,
				ed:      ed,
				palette: editorPaletteForMode(host.Store().Pack(), level.Style, level.EffectiveMode()),
				keys:    make(map[int]bool),
				mouse:   make(map[int]bool),
			}
			config := runtime.DefaultConfig()
			config.FrameLimit = 4 * time.Millisecond
			config.MaxSteps = 8
			driver := &editorDriver{session: session}
			rt := runtime.NewRuntime(config, driver)
			session.runtime = rt
			rt.SetScene(session)
			if err := rt.Run(); err == nil {
				return session.next, session.quit, nil
			} else {
				return "", false, err
			}

		} else {
			return "", false, fmt.Errorf("editor.Run: Upload scene: %w", err)
		}
	} else {
		return "", false, err
	}

}
