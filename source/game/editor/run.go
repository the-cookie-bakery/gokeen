package editor

import "fmt"

import maths "gokeen/engine/mathematics"
import "gokeen/engine/runtime"
import "gokeen/game/presentation"
import "gokeen/levels"
import "time"

// Run opens the level editor scene on the shared engine runtime.
func Run(host Host, id levels.LevelID) (string, bool, error) {
	level, _, err := host.Library().Load(id)
	if err != nil {

		return "", false, err
	}

	if err := presentation.UploadLevelScene(host.Renderer(), host.Store(), level); err != nil {

		return "", false, fmt.Errorf("upload scene: %w", err)
	}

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
	if err := rt.Run(); err != nil {

		return "", false, err
	}

	return session.next, session.quit, nil
}
