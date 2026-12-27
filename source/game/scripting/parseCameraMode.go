package scripting

import enginecamera "gokeen/engine/camera"

// parseCameraMode converts a script string into a camera mode.
func parseCameraMode(value string) enginecamera.Mode {
	switch value {

	case "third_person":
		return enginecamera.ModeThirdPerson

	case "scripted":
		return enginecamera.ModeScripted

	default:
		return enginecamera.ModeFirstPerson

	}
}
