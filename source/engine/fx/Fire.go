package fx

import maths "gokeen/engine/mathematics"

// Fire emits one short pulse of flame and rising soot.
func Fire(s *System, pos maths.Vec3) {
	FirePulse(s, pos, true)
}
