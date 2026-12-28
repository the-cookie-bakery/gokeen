package arena

import "gokeen/game/session"
import "gokeen/levels"

// UpdateVisual advances the actor visual animation.
func UpdateVisual(v *Visual, scales Scales, level *levels.Level, dt float32, lookup func(session.ActorID) *session.Actor) {
	switch {

	case v == nil:
		return

	case v.robot != nil:
		updateRobotVisual(v, scales, dt)

	case v.yorp != nil:
		updateYorpVisual(v, scales.YorpScale, scales.YorpOffsetY, dt, lookup)

	case v.garg != nil:
		updateGargVisual(v, gargParams(level, scales.GargScale, scales.GargOffsetY), dt, lookup)

	case v.vorticon != nil:
		updateVorticonVisual(v, scales.VorticonScale, scales.VorticonOffset, dt, lookup)

	case v.keen != nil:
		updateKeenVisual(v, scales.KeenScale, scales.KeenOffsetY, dt)

	}
}
