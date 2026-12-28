package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

// focusLookInput converts an actor's authoritative focus target into a
// model-space gaze direction and exact model-local target point for its rig.
// The target point accounts for the actor's visual scale and vertical offset.
func focusLookInput(a *session.Actor, lookup func(session.ActorID) *session.Actor, scale, offset_y float32) (maths.Vec3, maths.Vec3, float32) {

	if (a == nil || a.Focus == 0 || lookup == nil) == false {

		target := lookup(a.Focus - 1)
		if (target == nil || target.Alive == false) == false {

			origin := a.Eye()
			point := target.FocusPoint()
			dir := point.Sub(origin)
			if dir.LengthSquared() >= 1e-6 {

				dir = dir.Normalize()
				local_dir := worldToActorLocal(a, dir)
				if scale <= 0 {
					scale = 1
				}
				target_local := worldToActorLocal(a, point.Sub(a.Position.Add(maths.V3(0, offset_y, 0)))).Scale(1 / scale)
				return local_dir, target_local, 1

			} else {
				return maths.Vec3{}, maths.Vec3{}, 0
			}

		} else {
			return maths.Vec3{}, maths.Vec3{}, 0
		}

	} else {
		return maths.Vec3{}, maths.Vec3{}, 0
	}

}
