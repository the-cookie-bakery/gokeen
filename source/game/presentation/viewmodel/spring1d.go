package viewmodel

type spring1d struct {
	x, v float32
}

func (s *spring1d) step(dt, stiffness, damping float32) {

	if dt <= 0 {
		return
	}
	// Two substeps keep the springs stable across frame spikes.
	h := dt * 0.5
	for i := 0; i < 2; i++ {

		a := -stiffness*s.x - damping*s.v
		s.v += a * h
		s.x += s.v * h

	}

}

func (s *spring1d) impulse(vel float32) { s.v += vel }
