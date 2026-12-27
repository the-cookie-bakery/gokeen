package arena

import maths "gokeen/engine/mathematics"

// DecayTracers advances tracer lifetimes and hides expired beams.
func DecayTracers(tracers []Tracer, dt float32) {
	for i := range tracers {

		if tracers[i].ttl <= 0 {
			continue
		}
		tracers[i].ttl -= dt
		if tracers[i].ttl <= 0 {
			tracers[i].instance.SetTransform(maths.M4Scale(maths.Vec3{}))
		}

	}
}
