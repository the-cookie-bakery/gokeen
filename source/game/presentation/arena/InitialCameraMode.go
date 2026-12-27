package arena

import engcamera "gokeen/engine/camera"
import "gokeen/game/modes"
import "gokeen/levels"

// InitialCameraMode resolves the level/mode default camera mode.
func InitialCameraMode(level *levels.Level) engcamera.Mode {

	if level != nil {

		desired := modes.BuiltinRegistry().Resolve(level.EffectiveMode()).DefaultViewMode(level)
		if desired == levels.ViewThirdPerson {
			return engcamera.ModeThirdPerson
		}

	}
	return engcamera.ModeFirstPerson

}
