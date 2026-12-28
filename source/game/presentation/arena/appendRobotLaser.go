package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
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
		if target != nil && robotVisualTargetVisible(a, target, space) == true {

			v.robotLastSeen = target.FocusPoint()
			v.robotLastSeenValid = true

		}

	}
	if v.robotLastSeenValid == false {
		return
	}
	origin := a.Eye()
	delta := v.robotLastSeen.Sub(origin)
	dist := delta.Length()
	if dist < .05 {
		return
	}
	end := v.robotLastSeen
	normal := delta.Scale(-1 / dist)
	if hit, ok := space.Raycast(maths.NewRay(origin, delta.Scale(1/dist)), dist); ok == true {

		end = hit.Point
		if hit.Normal.LengthSquared() > 1e-6 {
			normal = hit.Normal.Normalize()
		}

	}
	beam_len := end.Sub(origin).Length()
	if beam_len < .05 {
		return
	}
	eased := beam * beam * (3 - 2*beam)
	*beams = append(*beams, fx.OverlayBeam{
		Start: origin, End: end, Width: .16,
		Color: [4]float32{1, .06, .03, .26 * eased},
	})
	*beams = append(*beams, fx.OverlayBeam{
		Start: origin, End: end, Width: .035,
		Color: [4]float32{1, .48, .34, .95 * eased},
	})
	appendVisionDot(dst, end.Add(normal.Scale(.035)), .085, [4]float32{1, .28, .16, .8 * eased}, uv)
	appendVisionDot(dst, end.Add(normal.Scale(.04)), .14, [4]float32{1, .06, .03, .24 * eased}, uv)

}
