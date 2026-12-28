package fx

import maths "gokeen/engine/mathematics"

// FirePulse lets hazard fields stagger soot independently of the flames.
func FirePulse(s *System, pos maths.Vec3, has_soot bool) {

	for i := 0; i < 4; i++ {

		life := s.randRange(.32, .65)
		p := pos.Add(maths.V3(s.randRange(-.3, .3), 0, s.randRange(-.3, .3)))
		s.addParticle(particle{
			pos: p, vel: maths.V3(s.randRange(-.5, .5), s.randRange(1.6, 3.8), 0),
			sizeA: .64, sizeB: .09, life: life, maxLife: life, rotVel: 3,
			colA: [4]float32{1, .27, .02, .87}, colB: [4]float32{1, .045, .01, 0},
			cell: CellSmoke, additive: true,
		})

	}
	s.AddLight(pos, [3]float32{1, .21, .03}, 3.8, s.randRange(2, 4), .09)
	if has_soot == false {
		return
	}
	life := s.randRange(2, 3)
	s.addParticle(particle{
		pos: pos.Add(maths.V3(0, .72, 0)), vel: maths.V3(s.randRange(-.7, .1), s.randRange(1.7, 2.4), 0),
		sizeA: .65, sizeB: 2.6, life: life, maxLife: life, rot: s.randRange(0, 6), rotVel: .8,
		colA: [4]float32{.045, .025, .035, .78}, colB: [4]float32{.18, .15, .17, 0}, cell: CellSmoke,
	})

}
