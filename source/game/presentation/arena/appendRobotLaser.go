package arena

import "gokeen/engine/fx"
import "gokeen/engine/physics"
import "gokeen/game/session"

func appendRobotLaser(v *Visual, space physics.Space, lookup func(session.ActorID) *session.Actor, uv [2]float32, beams *[]fx.OverlayBeam, dst *[]fx.Vertex) {

	a := v.actor
	beam := v.robotBeam
	if beam <= 0.01 || space == nil {
		return
	}
	if lookup != nil && a.Focus != 0 {

		target := lookup(a.Focus - 1)
		if a.CanSee(target, space) == true {

			v.robotLastSeen = target.FocusPoint()
			v.robotLastSeenValid = true

		}

	}
	if v.robotLastSeenValid == false {
		return
	}
	appendTargetLaser(a.Eye(), v.robotLastSeen, beam, space, uv, beams, dst)

}
