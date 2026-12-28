package arena

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"
import "math"

func robotVisualTargetVisible(a *session.Actor, target *session.Actor, space physics.Space) bool {

	if a != nil && target != nil && target.Alive == true && target.Team.Enemy(a.Team) == true {

		eye := a.Eye()
		delta := target.FocusPoint().Sub(eye)
		dist := delta.Length()
		if dist <= float32(session.RobotVisionRange) {

			flat := maths.V3(delta.X, 0, delta.Z)
			flat_len := flat.Length()
			if flat_len > 1e-4 {

				forward := a.Direction()
				cos_angle := flat.Dot(forward) / flat_len
				if cos_angle < float32(math.Cos(float64(session.RobotFovHalfAngle))) {
					return false
				}

			}
			if space == nil || dist < .05 {
				return true
			} else {

				dir := delta.Scale(1 / dist)
				_, blocked := space.Raycast(maths.NewRay(eye, dir), dist-.2)
				return blocked == false

			}

		} else {
			return false
		}

	} else {
		return false
	}

}
