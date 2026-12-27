package fx

import maths "gokeen/engine/mathematics"

func (s *System) Plasma(origin, velocity maths.Vec3, life float32) {
	col := [4]float32{.25, 1, .05, 1}
	s.SpawnGlow(origin, col, .45, .12)
	s.addParticle(particle{pos: origin, vel: velocity, life: life, maxLife: life,
		sizeA: .43, sizeB: .43, colA: col, colB: col, cell: CellGlow, additive: true, plasma: true})
}

func (s *System) PlasmaImpact(point, normal maths.Vec3) {
	nearest, index := float32(4), -1
	for i, p := range s.particles {
		if p.plasma && p.life > 0 {
			if d := p.pos.Sub(point).LengthSquared(); d < nearest {
				nearest, index = d, i
			}
		}
	}
	if index >= 0 {
		s.particles[index].life = 0
	}
	s.WorldImpact(point, normal, [4]float32{.32, 1, .08, 1})
}
