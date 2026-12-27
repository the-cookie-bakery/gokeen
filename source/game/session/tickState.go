package session

import maths "gokeen/engine/mathematics"

// tickState holds per-tick transient state passed between session systems.
type tickState struct {
	dt            float32
	cmds          []Command
	firing        []bool
	reload        []bool
	blockedCharge []bool
	prevPositions []maths.Vec3
}
