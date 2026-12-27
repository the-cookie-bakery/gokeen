package physics

import "math"
import maths "gokeen/engine/mathematics"

// SeparateDynamicBodies resolves horizontal overlap between capsule dynamic
// bodies matching layer_mask and projects pushed bodies out of static/kinematic
// geometry. It preserves deterministic body order and returns true when any
// body moved.
func (w *World) SeparateDynamicBodies(layer_mask uint32, iterations int) bool {
	if w == nil || iterations <= 0 {

		return false
	}

	any_moved := false
	ids := make([]BodyID, 0)
	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false || body.Motion != MotionDynamic {

			continue
		}

		if layer_mask != 0 && body.Layer&layer_mask == 0 {

			continue
		}

		ids = append(ids, id)
	}
	for iteration := 0; iteration < iterations; iteration++ {
		moved := false
		for ii := 0; ii < len(ids); ii++ {
			a := w.bodies[ids[ii]]
			for jj := ii + 1; jj < len(ids); jj++ {
				b := w.bodies[ids[jj]]
				if a.Position.Y+a.Height <= b.Position.Y+0.02 || b.Position.Y+b.Height <= a.Position.Y+0.02 {

					continue
				}

				dx := a.Position.X - b.Position.X
				dz := a.Position.Z - b.Position.Z
				min_dist := a.Radius + b.Radius
				dist_sq := dx*dx + dz*dz
				if dist_sq >= min_dist*min_dist {

					continue
				}

				var nx, nz float32
				dist := float32(math.Sqrt(float64(dist_sq)))
				if dist > 1e-4 {

					nx, nz = dx/dist, dz/dist
				} else if a.Owner < b.Owner {

					nx = 1
				} else {

					nx = -1
				}

				pen := min_dist - dist
				mass_a := a.Mass
				if mass_a <= 0 {

					mass_a = 1
				}

				mass_b := b.Mass
				if mass_b <= 0 {

					mass_b = 1
				}

				inv_a, inv_b := 1/mass_a, 1/mass_b
				total := inv_a + inv_b
				if total <= 0 {

					continue
				}

				move_a := pen * (inv_a / total)
				move_b := pen * (inv_b / total)
				a.Position.X += nx * move_a
				a.Position.Z += nz * move_a
				b.Position.X -= nx * move_b
				b.Position.Z -= nz * move_b
				moved = true
				any_moved = true
			}
		}
		for _, id := range ids {
			body := w.bodies[id]
			capsule := body.Capsule()
			resolved, hit := w.ResolveCapsuleFiltered(capsule, LayerWorld|LayerKinematic)
			if hit == true {

				body.Position = resolved.A.Sub(maths.V3(0, body.Radius, 0))
			}
		}

		if moved == false {

			break
		}
	}

	return any_moved
}
