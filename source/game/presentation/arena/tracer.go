package arena

import (
	"gokeen/assets"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/game/presentation"
)

type Tracer struct {
	instance *vulkan.MeshInstance
	start    maths.Vec3
	end      maths.Vec3
	ttl      float32
}

// NewTracers creates a deterministic pool of beam tracer instances.
func NewTracers(renderer *vulkan.Renderer, store *assets.Store, count int) ([]Tracer, error) {
	tracers := make([]Tracer, count)
	for i := range tracers {
		inst, err := presentation.AddMeshInstance(renderer, store, "shared/mesh/effect/laser_bolt")
		if err != nil {
			return nil, err
		}
		inst.SetTransform(maths.M4Scale(maths.Vec3{}))
		tracers[i].instance = inst
	}
	return tracers, nil
}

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

// DrawTracers updates beam transforms for active tracers.
func DrawTracers(tracers []Tracer) {
	for i := range tracers {
		if tracers[i].ttl <= 0 {
			continue
		}
		start := tracers[i].start
		end := tracers[i].end
		if end.Sub(start).Length() < 0.05 {
			continue
		}
		tracers[i].instance.SetTransform(beamMatrix(start, end, 0.035))
	}
}

func beamMatrix(start, end maths.Vec3, thickness float32) maths.Mat4 {
	d := end.Sub(start)
	length := d.Length()
	if length < 1e-4 {
		return maths.M4Scale(maths.Vec3{})
	}
	z := d.Scale(1 / length)
	up := maths.V3(0, 1, 0)
	if z.Y > 0.99 || z.Y < -0.99 {
		up = maths.V3(1, 0, 0)
	}
	x := up.Cross(z).Normalize()
	y := z.Cross(x).Normalize()
	c := start.Add(end).Scale(0.5)
	return maths.Mat4{
		x.X * thickness, x.Y * thickness, x.Z * thickness, 0,
		y.X * thickness, y.Y * thickness, y.Z * thickness, 0,
		z.X * length, z.Y * length, z.Z * length, 0,
		c.X, c.Y, c.Z, 1,
	}
}
