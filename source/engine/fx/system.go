package fx

import (
	"math"

	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
)

const (
	MaxParticles = 900
	MaxDecals    = 160
	MaxBeams     = 64
	MaxLights    = 40
)

type particle struct {
	pos, vel      maths.Vec3
	gravity, drag float32
	rot, rotVel   float32
	sizeA, sizeB  float32
	life, maxLife float32
	colA, colB    [4]float32
	cell          uint8
	additive      bool
}

type decal struct {
	pos, normal maths.Vec3
	size        float32
	rot         float32
	cell        uint8
	col         [4]float32
	life        float32
	maxLife     float32
}

type beam struct {
	start, end maths.Vec3
	width      float32
	col        [4]float32
	life       float32
	maxLife    float32
}

type lightPulse struct {
	pos       maths.Vec3
	color     [3]float32
	radius    float32
	intensity float32
	life      float32
	maxLife   float32
}

type blobShadow struct {
	pos    maths.Vec3
	normal maths.Vec3
	radius float32
	alpha  float32
}

// Light is a transient dynamic light produced by muzzle flashes, hits, and
// spawn effects. The renderer adds these to the scene light list.
type Light struct {
	Position  maths.Vec3
	Color     [3]float32
	Radius    float32
	Intensity float32
}

type System struct {
	particles []particle
	decals    []decal
	beams     []beam
	lights    []lightPulse
	blobs     []blobShadow
	Additive  []Vertex
	Alpha     []Vertex
	rng       uint64
	// GoreScale scales blood particle/mist/decal counts: 1 full, 0.5 reduced,
	// 0 disabled (callers skip spawning gore entirely at zero).
	GoreScale float32
}

func NewSystem(seed uint64) *System {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	s := &System{rng: seed, GoreScale: 1}
	s.Additive = make([]Vertex, 0, 4096)
	s.Alpha = make([]Vertex, 0, 4096)
	return s
}

func (s *System) rand() float32 {
	x := s.rng
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	s.rng = x
	return float32(x>>40) / float32(1<<24)
}

func (s *System) randRange(a, b float32) float32 { return a + (b-a)*s.rand() }

func (s *System) addParticle(p particle) {
	if len(s.particles) >= MaxParticles {
		return
	}
	s.particles = append(s.particles, p)
}

func (s *System) addDecal(d decal) {
	if len(s.decals) >= MaxDecals {
		copy(s.decals, s.decals[1:])
		s.decals = s.decals[:len(s.decals)-1]
	}
	if d.maxLife <= 0 {
		d.maxLife = d.life
	}
	s.decals = append(s.decals, d)
}

func (s *System) AddLight(pos maths.Vec3, color [3]float32, radius, intensity, life float32) {
	if len(s.lights) >= MaxLights {
		copy(s.lights, s.lights[1:])
		s.lights = s.lights[:len(s.lights)-1]
	}
	s.lights = append(s.lights, lightPulse{pos: pos, color: color, radius: radius, intensity: intensity, life: life, maxLife: life})
}

func (s *System) MuzzleFlash(pos maths.Vec3, col [4]float32) {
	s.addParticle(particle{
		pos: pos, sizeA: 0.28, sizeB: 0.15, life: 0.055, maxLife: 0.055,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellMuzzle, additive: true,
		rot: s.randRange(-1.5, 1.5),
	})
	glow := [4]float32{col[0], col[1], col[2], col[3] * 0.45}
	s.addParticle(particle{
		pos: pos, sizeA: 0.34, sizeB: 0.16, life: 0.055, maxLife: 0.055,
		colA: glow, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellGlow, additive: true,
	})
	s.AddLight(pos, [3]float32{col[0], col[1], col[2]}, 7, 2.4, 0.08)
}

func (s *System) Beam(start, end maths.Vec3, width float32, col [4]float32, life float32) {
	if len(s.beams) >= MaxBeams {
		copy(s.beams, s.beams[1:])
		s.beams = s.beams[:len(s.beams)-1]
	}
	if life <= 0 {
		life = 0.09
	}
	s.beams = append(s.beams, beam{start: start, end: end, width: width, col: col, life: life, maxLife: life})
}

func (s *System) WorldImpact(point, normal maths.Vec3, col [4]float32) {
	if normal.LengthSquared() < 1e-6 {
		normal = maths.V3(0, 1, 0)
	}
	normal = normal.Normalize()
	// Bright flash.
	s.addParticle(particle{
		pos: point.Add(normal.Scale(0.04)), sizeA: 0.24, sizeB: 0.09, life: 0.06, maxLife: 0.06,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellFlash, additive: true,
	})
	// Sparks.
	for i := 0; i < 6; i++ {
		dir := normal.Add(maths.V3(s.randRange(-0.9, 0.9), s.randRange(-0.5, 0.9), s.randRange(-0.9, 0.9))).Normalize()
		spd := s.randRange(2.5, 7)
		s.addParticle(particle{
			pos: point.Add(normal.Scale(0.05)), vel: dir.Scale(spd),
			gravity: 9, drag: 1.2, sizeA: s.randRange(0.08, 0.15), sizeB: 0.02,
			life: s.randRange(0.18, 0.4), maxLife: 0.4,
			colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellSpark, additive: true,
			rot: float32(math.Atan2(float64(dir.Y), float64(dir.X))),
		})
	}
	// Small puff of smoke.
	smoke := [4]float32{0.45, 0.47, 0.52, 0.28}
	s.addParticle(particle{
		pos: point.Add(normal.Scale(0.08)), vel: normal.Scale(0.45),
		drag: 2.2, sizeA: 0.22, sizeB: 0.55, life: 0.45, maxLife: 0.45,
		colA: smoke, colB: [4]float32{0.4, 0.42, 0.46, 0}, cell: CellSmoke, additive: false,
		rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.7, 0.7),
	})
	// Scorch mark aligned to the surface.
	if normal.Y > -0.95 {
		scorch := [4]float32{0.03, 0.03, 0.035, 0.72}
		s.addDecal(decal{
			pos: point, normal: normal, size: s.randRange(0.32, 0.45), rot: s.randRange(0, 6.28),
			cell: CellScorch, col: scorch, life: 26,
		})
	}
	s.AddLight(point.Add(normal.Scale(0.15)), [3]float32{col[0], col[1], col[2]}, 6, 1.6, 0.09)
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func flashColor(c [4]float32, a float32) [4]float32 {
	return [4]float32{minf(1, c[0]+0.35), minf(1, c[1]+0.3), minf(1, c[2]+0.25), a}
}

func scaleColor(c [4]float32, f float32) [4]float32 {
	return [4]float32{c[0] * f, c[1] * f, c[2] * f, c[3]}
}

func (s *System) BloodHit(point, direction maths.Vec3, col [4]float32, headshot bool) {
	if s == nil {
		return
	}
	scale := s.GoreScale
	if scale <= 0 {
		return
	}
	count := 5
	if headshot {
		count = 9
	}
	count = int(float32(count)*scale + 0.5)
	if count < 1 {
		count = 1
	}
	dir := direction
	if dir.LengthSquared() < 1e-6 {
		dir = maths.V3(0, 0, -1)
	}
	dir = dir.Normalize()
	for i := 0; i < count; i++ {
		vel := dir.Scale(s.randRange(1.5, 4.5)).Add(maths.V3(s.randRange(-2.2, 2.2), s.randRange(0.2, 2.6), s.randRange(-2.2, 2.2)))
		c := scaleColor(col, s.randRange(0.75, 1.1))
		s.addParticle(particle{
			pos: point, vel: vel, gravity: 9.5, drag: 0.7,
			sizeA: s.randRange(0.06, 0.13), sizeB: 0.03,
			life: s.randRange(0.28, 0.6), maxLife: 0.6,
			colA: c, colB: scaleColor(c, 0.7), cell: CellDroplet, additive: false,
		})
	}
	mistN := 2
	if headshot {
		mistN = 4
	}
	mistN = int(float32(mistN)*scale + 0.5)
	if mistN < 1 {
		mistN = 1
	}
	for i := 0; i < mistN; i++ {
		c := col
		c[3] = 0.35
		s.addParticle(particle{
			pos:  point.Add(maths.V3(s.randRange(-0.12, 0.12), s.randRange(-0.12, 0.12), s.randRange(-0.12, 0.12))),
			vel:  maths.V3(s.randRange(-0.8, 0.8), s.randRange(0.2, 1.2), s.randRange(-0.8, 0.8)),
			drag: 2.4, sizeA: 0.16, sizeB: s.randRange(0.45, 0.75), life: s.randRange(0.28, 0.5), maxLife: 0.5,
			colA: c, colB: [4]float32{c[0], c[1], c[2], 0}, cell: CellMist, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-1, 1),
		})
	}
	flashCol := flashColor(col, 0.85)
	s.addParticle(particle{
		pos: point, sizeA: 0.28, sizeB: 0.1, life: 0.07, maxLife: 0.07,
		colA: flashCol, colB: [4]float32{flashCol[0], flashCol[1], flashCol[2], 0}, cell: CellFlash, additive: true,
	})
}

// BloodDeath spawns a large burst plus floor splats near the death position.
func (s *System) BloodDeath(world *physics.Mesh, pos maths.Vec3, col [4]float32, big bool) {
	if s == nil || s.GoreScale <= 0 {
		return
	}
	drops := 14
	mist := 5
	gibs := 3
	if big {
		drops = 28
		mist = 9
		gibs = 7
	}
	drops = int(float32(drops)*s.GoreScale + 0.5)
	mist = int(float32(mist)*s.GoreScale + 0.5)
	gibs = int(float32(gibs)*s.GoreScale + 0.5)
	center := pos.Add(maths.V3(0, 1.0, 0))
	for i := 0; i < drops; i++ {
		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.0, 5.5)
		vel := maths.V3(float32(math.Cos(float64(ang)))*horiz, s.randRange(2.0, 6.5), float32(math.Sin(float64(ang)))*horiz)
		if big {
			vel = vel.Scale(1.25)
		}
		c := scaleColor(col, s.randRange(0.7, 1.1))
		s.addParticle(particle{
			pos: center, vel: vel, gravity: 12, drag: 0.5,
			sizeA: s.randRange(0.08, 0.2), sizeB: 0.035,
			life: s.randRange(0.45, 1.0), maxLife: 1.0,
			colA: c, colB: scaleColor(c, 0.65), cell: CellDroplet, additive: false,
		})
	}
	for i := 0; i < gibs; i++ {
		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.0, 4.0)
		c := scaleColor(col, s.randRange(0.65, 0.95))
		s.addParticle(particle{
			pos: center, vel: maths.V3(float32(math.Cos(float64(ang)))*horiz, s.randRange(2.5, 6), float32(math.Sin(float64(ang)))*horiz),
			gravity: 13, drag: 0.5, rot: s.randRange(0, 6.28), rotVel: s.randRange(-8, 8),
			sizeA: s.randRange(0.14, 0.26), sizeB: s.randRange(0.1, 0.18),
			life: s.randRange(0.6, 1.1), maxLife: 1.1,
			colA: c, colB: scaleColor(c, 0.7), cell: CellGib, additive: false,
		})
	}
	for i := 0; i < mist; i++ {
		c := col
		c[3] = 0.4
		s.addParticle(particle{
			pos:  center.Add(maths.V3(s.randRange(-0.3, 0.3), s.randRange(-0.4, 0.4), s.randRange(-0.3, 0.3))),
			vel:  maths.V3(s.randRange(-1.2, 1.2), s.randRange(0.3, 1.8), s.randRange(-1.2, 1.2)),
			drag: 2.0, sizeA: 0.3, sizeB: s.randRange(0.8, 1.35), life: s.randRange(0.55, 1.1), maxLife: 1.1,
			colA: c, colB: [4]float32{c[0], c[1], c[2], 0}, cell: CellMist, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.8, 0.8),
		})
	}
	flashCol := flashColor(col, 0.9)
	s.addParticle(particle{
		pos: center, sizeA: 0.7, sizeB: 0.25, life: 0.09, maxLife: 0.09,
		colA: flashCol, colB: [4]float32{flashCol[0], flashCol[1], flashCol[2], 0}, cell: CellFlash, additive: true,
	})
	s.AddLight(center, [3]float32{col[0], col[1], col[2]}, 8, 2.4, 0.16)

	if world == nil {
		return
	}
	// Floor splats around the death position.
	splats := 3
	if big {
		splats = 6
	}
	splats = int(float32(splats)*s.GoreScale + 0.5)
	if splats < 1 {
		splats = 1
	}
	offsets := []struct{ x, z float32 }{{0, 0}, {0.65, 0.25}, {-0.55, 0.4}, {0.2, -0.7}, {-0.7, -0.45}, {0.9, -0.35}}
	for i := 0; i < splats && i < len(offsets); i++ {
		o := offsets[i]
		rad := float32(1.0)
		if big {
			rad = 1.45
		}
		x := pos.X + o.x*rad + s.randRange(-0.15, 0.15)
		z := pos.Z + o.z*rad + s.randRange(-0.15, 0.15)
		hit, ok := world.Raycast(maths.NewRay(maths.V3(x, pos.Y+0.5, z), maths.V3(0, -1, 0)), 6)
		if !ok || hit.Normal.Y < 0.55 {
			continue
		}
		if hit.Point.Y < pos.Y-4 || hit.Point.Y > pos.Y+2.5 {
			continue
		}
		c := col
		c[3] = s.randRange(0.68, 0.88)
		size := s.randRange(0.55, 0.85)
		if big {
			size = s.randRange(0.9, 1.45)
		}
		cell := CellSplat1 + uint8(i%4)
		s.addDecal(decal{
			pos: hit.Point, normal: hit.Normal, size: size, rot: s.randRange(0, 6.28),
			cell: cell, col: c, life: 42,
		})
	}
}

func (s *System) SpawnRing(pos maths.Vec3, col [4]float32, size float32, life float32) {
	s.addParticle(particle{
		pos: pos, sizeA: size * 0.25, sizeB: size, life: life, maxLife: life,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellRing, additive: true,
	})
}

func (s *System) SpawnGlow(pos maths.Vec3, col [4]float32, size float32, life float32) {
	s.addParticle(particle{
		pos: pos, sizeA: size, sizeB: size * 0.4, life: life, maxLife: life,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellGlow, additive: true,
	})
}

func (s *System) SpawnDust(pos maths.Vec3, col [4]float32, count int) {
	for i := 0; i < count; i++ {
		ang := s.randRange(0, 2*math.Pi)
		spd := s.randRange(0.4, 1.6)
		s.addParticle(particle{
			pos:  pos.Add(maths.V3(s.randRange(-0.2, 0.2), 0.1, s.randRange(-0.2, 0.2))),
			vel:  maths.V3(float32(math.Cos(float64(ang)))*spd, s.randRange(0.2, 0.8), float32(math.Sin(float64(ang)))*spd),
			drag: 2.5, sizeA: 0.18, sizeB: s.randRange(0.45, 0.7), life: s.randRange(0.35, 0.65), maxLife: 0.65,
			colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellDust, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.6, 0.6),
		})
	}
}

// Update advances all particles, decals, beams, and pulses. Negative dt is
// ignored; dt is clamped to avoid large jumps after a stall.
func (s *System) Update(dt float32) {
	if s == nil || dt <= 0 {
		return
	}
	if dt > 0.05 {
		dt = 0.05
	}
	kept := s.particles[:0]
	for _, p := range s.particles {
		p.life -= dt
		if p.life <= 0 {
			continue
		}
		p.vel.Y -= p.gravity * dt
		if p.drag > 0 {
			d := float32(math.Exp(-float64(p.drag * dt)))
			p.vel = p.vel.Scale(d)
		}
		p.pos = p.pos.Add(p.vel.Scale(dt))
		p.rot += p.rotVel * dt
		kept = append(kept, p)
	}
	s.particles = kept

	keptD := s.decals[:0]
	for _, d := range s.decals {
		d.life -= dt
		if d.life <= 0 {
			continue
		}
		keptD = append(keptD, d)
	}
	s.decals = keptD

	keptB := s.beams[:0]
	for _, b := range s.beams {
		b.life -= dt
		if b.life <= 0 {
			continue
		}
		keptB = append(keptB, b)
	}
	s.beams = keptB

	keptL := s.lights[:0]
	for _, l := range s.lights {
		l.life -= dt
		if l.life <= 0 {
			continue
		}
		keptL = append(keptL, l)
	}
	s.lights = keptL
}

func cellUV(cell uint8) (u0, v0, u1, v1 float32) {
	col := int(cell % AtlasCols)
	row := int(cell / AtlasCols)
	pad := float32(0.5) / AtlasSize
	u0 = (float32(col*CellPixels) + 0.5) / AtlasSize
	v0 = (float32(row*CellPixels) + 0.5) / AtlasSize
	u1 = (float32((col+1)*CellPixels) - 0.5) / AtlasSize
	v1 = (float32((row+1)*CellPixels) - 0.5) / AtlasSize
	_ = pad
	return
}

func appendQuad(dst []Vertex, a, b, c, d maths.Vec3, u0, v0, u1, v1 float32, col [4]float32) []Vertex {
	uvA := [2]float32{u0, v0}
	uvB := [2]float32{u1, v0}
	uvC := [2]float32{u1, v1}
	uvD := [2]float32{u0, v1}
	return append(dst,
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col},
		Vertex{[3]float32{b.X, b.Y, b.Z}, uvB, col},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col},
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col},
		Vertex{[3]float32{d.X, d.Y, d.Z}, uvD, col},
	)
}

func lerpColor(a, b [4]float32, t float32) [4]float32 {
	return [4]float32{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t, a[2] + (b[2]-a[2])*t, a[3] + (b[3]-a[3])*t}
}

// ClearBlobShadows clears the per-frame contact shadow list. Callers rebuild
// actor blobs each frame after updating actor positions.
func (s *System) ClearBlobShadows() {
	if s != nil {
		s.blobs = s.blobs[:0]
	}
}

// AddBlobShadow queues a soft circular contact shadow aligned to an arbitrary
// surface normal. It is emitted into the alpha batch during Build.
func (s *System) AddBlobShadow(pos, normal maths.Vec3, radius, alpha float32) {
	if s == nil || radius <= 0 || alpha <= 0 {
		return
	}
	if normal.LengthSquared() < 1e-6 {
		normal = maths.V3(0, 1, 0)
	}
	if len(s.blobs) >= 128 {
		return
	}
	s.blobs = append(s.blobs, blobShadow{
		pos: pos, normal: normal.Normalize(), radius: radius, alpha: alpha,
	})
}

// Build emits camera-facing particle quads and surface-aligned decals into the
// additive and alpha vertex batches for this frame.
func (s *System) Build(cameraPos, cameraRight, cameraUp maths.Vec3) {
	if s == nil {
		return
	}
	s.Additive = s.Additive[:0]
	s.Alpha = s.Alpha[:0]

	// Soft contact shadows under actors (alpha). These are surface-aligned
	// quads using the radial glow mask tinted dark.
	for _, b := range s.blobs {
		n := b.normal
		if n.LengthSquared() < 1e-6 {
			continue
		}
		n = n.Normalize()
		ref := maths.V3(0, 1, 0)
		if math.Abs(float64(n.Y)) > 0.9 {
			ref = maths.V3(1, 0, 0)
		}
		t := ref.Cross(n).Normalize()
		bit := n.Cross(t).Normalize()
		ax := t.Scale(b.radius)
		ay := bit.Scale(b.radius)
		center := b.pos.Add(n.Scale(0.026))
		u0, v0, u1, v1 := cellUV(CellGlow)
		col := [4]float32{0.012, 0.016, 0.026, b.alpha}
		p0 := center.Sub(ax).Sub(ay)
		p1 := center.Add(ax).Sub(ay)
		p2 := center.Add(ax).Add(ay)
		p3 := center.Sub(ax).Add(ay)
		s.Alpha = appendQuad(s.Alpha, p0, p1, p2, p3, u0, v0, u1, v1, col)
	}

	// Decals next (alpha).
	for _, d := range s.decals {
		n := d.normal
		if n.LengthSquared() < 1e-6 {
			continue
		}
		n = n.Normalize()
		ref := maths.V3(0, 1, 0)
		if math.Abs(float64(n.Y)) > 0.9 {
			ref = maths.V3(1, 0, 0)
		}
		t := ref.Cross(n).Normalize()
		b := n.Cross(t).Normalize()
		cs := float32(math.Cos(float64(d.rot)))
		sn := float32(math.Sin(float64(d.rot)))
		ax := t.Scale(cs).Add(b.Scale(sn)).Scale(d.size)
		ay := b.Scale(cs).Sub(t.Scale(sn)).Scale(d.size)
		center := d.pos.Add(n.Scale(0.018))
		col := d.col
		if d.maxLife > 0 && d.life < 1.5 {
			col[3] *= d.life / 1.5
		}
		u0, v0, u1, v1 := cellUV(d.cell)
		p0 := center.Sub(ax).Sub(ay)
		p1 := center.Add(ax).Sub(ay)
		p2 := center.Add(ax).Add(ay)
		p3 := center.Sub(ax).Add(ay)
		s.Alpha = appendQuad(s.Alpha, p0, p1, p2, p3, u0, v0, u1, v1, col)
	}

	// Particles.
	for _, p := range s.particles {
		t := 1 - p.life/p.maxLife
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		size := p.sizeA + (p.sizeB-p.sizeA)*t
		if size <= 0.0001 {
			continue
		}
		col := lerpColor(p.colA, p.colB, t)
		cs := float32(math.Cos(float64(p.rot)))
		sn := float32(math.Sin(float64(p.rot)))
		rx := cameraRight.Scale(cs).Add(cameraUp.Scale(sn)).Scale(size)
		uy := cameraUp.Scale(cs).Sub(cameraRight.Scale(sn)).Scale(size)
		u0, v0, u1, v1 := cellUV(p.cell)
		a := p.pos.Sub(rx).Sub(uy)
		b := p.pos.Add(rx).Sub(uy)
		c := p.pos.Add(rx).Add(uy)
		d := p.pos.Sub(rx).Add(uy)
		if p.additive {
			s.Additive = appendQuad(s.Additive, a, b, c, d, u0, v0, u1, v1, col)
		} else {
			s.Alpha = appendQuad(s.Alpha, a, b, c, d, u0, v0, u1, v1, col)
		}
	}

	// Beams (additive).
	for _, b := range s.beams {
		dir := b.end.Sub(b.start)
		length := dir.Length()
		if length < 1e-4 {
			continue
		}
		dir = dir.Scale(1 / length)
		mid := b.start.Add(b.end).Scale(0.5)
		view := cameraPos.Sub(mid)
		side := dir.Cross(view)
		if side.LengthSquared() < 1e-8 {
			side = cameraRight
		}
		side = side.Normalize().Scale(b.width * 0.5)
		t := 1 - b.life/b.maxLife
		col := b.col
		col[3] *= (1 - t) * (1 - t)
		// The beam cell is narrow across U and soft-faded along V, so U maps
		// across the width and V runs from start to end.
		u0, v0, u1, v1 := cellUV(CellBeam)
		s.Additive = appendQuad(s.Additive, b.start.Sub(side), b.start.Add(side), b.end.Add(side), b.end.Sub(side), u0, v0, u1, v1, col)
	}
}

// ActiveLights returns current transient lights with intensity faded by life.
func (s *System) ActiveLights() []Light {
	if s == nil || len(s.lights) == 0 {
		return nil
	}
	out := make([]Light, 0, len(s.lights))
	for _, l := range s.lights {
		fade := l.life / l.maxLife
		if fade < 0 {
			fade = 0
		}
		out = append(out, Light{Position: l.pos, Color: l.color, Radius: l.radius, Intensity: l.intensity * fade})
	}
	return out
}
