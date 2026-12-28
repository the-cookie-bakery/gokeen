package fx

import (
	"math"

	maths "gokeen/engine/mathematics"
)

// ShimmerWave spawns a pale blue-white magical projectile with a soft glow.
// It is visually distinct from the robot's compact green plasma bolt.
func (s *System) ShimmerWave(origin, velocity maths.Vec3, life float32) {
	col := [4]float32{0.62, 0.88, 1.0, 1}
	s.SpawnGlow(origin, col, 0.72, 0.18)
	s.addParticle(particle{
		pos: origin, vel: velocity, life: life, maxLife: life,
		sizeA: 0.62, sizeB: 0.34, colA: col, colB: [4]float32{0.42, 0.66, 1.0, 0.15},
		cell: CellGlow, additive: true,
	})
}

// ShimmerWaveImpact emits a cold, bright ring of short beams and an impact
// flash. It is intentionally separate from plasma impact bookkeeping.
func (s *System) ShimmerWaveImpact(point, normal maths.Vec3) {
	col := [4]float32{0.62, 0.88, 1.0, 0.95}
	s.WorldImpact(point, normal, col)
	for index := 0; index < 6; index++ {
		angle := float64(index) * (2.0 * math.Pi / 6.0)
		dir := maths.V3(float32(math.Cos(angle)), float32(math.Sin(angle)), float32(math.Cos(angle+1.2)))
		if dir.LengthSquared() < 1e-5 {
			continue
		}
		dir = dir.Normalize()
		s.Beam(point.Add(dir.Scale(0.12)), point.Add(dir.Scale(0.62)), 0.035, col, 0.16)
	}
}
