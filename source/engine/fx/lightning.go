package fx

import (
	"math"

	maths "gokeen/engine/mathematics"
)

func arcRand(seed uint64, i int) float32 {
	x := seed + uint64(i+1)*0x9e3779b97f4a7c15
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return float32(x>>40) / float32(1<<24)
}

// LightningArc draws a short jagged blue/white discharge between two points.
// It is intended for zap-gun hits on enemies and leaves sparks plus a cold
// dynamic light without depending on the caller's shared RNG sequence.
func (s *System) LightningArc(start, end maths.Vec3, seed uint64, width, life float32) {
	if s == nil {
		return
	}
	d := end.Sub(start)
	length := d.Length()
	if length < 0.01 {
		return
	}
	if width <= 0 {
		width = 0.035
	}
	if life <= 0 {
		life = 0.14
	}
	dir := d.Scale(1 / length)
	up := maths.V3(0, 1, 0)
	if math.Abs(float64(dir.Dot(up))) > 0.92 {
		up = maths.V3(1, 0, 0)
	}
	side := dir.Cross(up).Normalize()
	up = side.Cross(dir).Normalize()
	const segments = 6
	prev := start
	for i := 1; i <= segments; i++ {
		t := float32(i) / segments
		p := start.Add(d.Scale(t))
		if i < segments {
			amp := length * 0.13 * (0.55 + 0.9*arcRand(seed, i*3))
			off := side.Scale((arcRand(seed, i*3+1)*2 - 1) * amp).
				Add(up.Scale((arcRand(seed, i*3+2)*2 - 1) * amp))
			p = p.Add(off)
		}
		// Cyan halo, then a bright white core.
		s.Beam(prev, p, width*2.2, [4]float32{0.10, 0.48, 1.0, 0.72}, life)
		s.Beam(prev, p, width, [4]float32{0.94, 0.98, 1.0, 0.96}, life*0.88)
		prev = p
	}
	for i := 0; i < 3; i++ {
		origin := start.Add(d.Scale(arcRand(seed, 40+i)))
		dir2 := maths.V3(arcRand(seed, 50+i)*2-1, arcRand(seed, 60+i)*1.2+0.2, arcRand(seed, 70+i)*2-1).Normalize()
		s.addParticle(particle{
			pos: origin, vel: dir2.Scale(2.5 + 3.5*arcRand(seed, 80+i)), gravity: 4.5, drag: 1.8,
			sizeA: 0.075, sizeB: 0.015, life: 0.12 + 0.12*arcRand(seed, 90+i), maxLife: 0.24,
			colA: [4]float32{0.72, 0.92, 1.0, 0.95}, colB: [4]float32{0.1, 0.4, 1.0, 0}, cell: CellSpark, additive: true,
		})
	}
	mid := start.Add(d.Scale(0.5))
	s.SpawnGlow(mid, [4]float32{0.55, 0.86, 1.0, 0.62}, 0.34+length*0.06, life)
	s.AddLight(mid, [3]float32{0.32, 0.68, 1.0}, 5.5+length*0.25, 1.8, life)
}
