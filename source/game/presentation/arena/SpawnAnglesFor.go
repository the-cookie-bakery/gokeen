package arena

import maths "gokeen/engine/mathematics"
import "gokeen/levels"

// SpawnAnglesFor returns the level's authored spawn yaw/pitch in radians.
func SpawnAnglesFor(level *levels.Level) SpawnAngles {

	if level != nil {

		r := level.Spawn.Rotation
		return SpawnAngles{Pitch: r[0] * maths.DegToRad, Yaw: r[1] * maths.DegToRad}

	} else {
		return SpawnAngles{}
	}

}
