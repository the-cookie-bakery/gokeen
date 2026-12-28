package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

func appendTargetLaser(origin, end maths.Vec3, beam float32, space physics.Space, uv [2]float32, beams *[]fx.OverlayBeam, dst *[]fx.Vertex) {

	delta := end.Sub(origin)
	dist := delta.Length()
	if dist < .05 {
		return
	}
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
