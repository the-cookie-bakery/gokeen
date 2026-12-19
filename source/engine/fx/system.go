package fx

import (
	"math"
	"sort"

	maths "gokeen/engine/mathematics"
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
	stretch     float32 // elongation along the decal tangent axis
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

// Surface classifies world geometry for impact effect selection.
type Surface uint8

const (
	SurfaceWall Surface = iota
	SurfaceFloor
	SurfaceCeiling
)

type System struct {
	particles  []particle
	decals     []decal
	beams      []beam
	lights     []lightPulse
	blobs      []blobShadow
	bloodDrops []bloodDrop
	blood      []bloodStain
	Additive   []Vertex
	Alpha      []Vertex
	Blood      []BloodVertex
	rng        uint64
	time       float32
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
	s.WorldImpactSurface(point, normal, col, SurfaceWall)
}

func (s *System) WorldImpactSurface(point, normal maths.Vec3, col [4]float32, surface Surface) {
	s.WorldImpactDirectional(point, normal, maths.Vec3{}, col, surface)
}

// WorldImpactDirectional spawns surface-aware impact feedback. incidentDir is
// the projectile travel direction; it orients and stretches the burn mark
// along the surface so grazing hits leave a directional scorch/ablation streak.
func (s *System) WorldImpactDirectional(point, normal, incidentDir maths.Vec3, col [4]float32, surface Surface) {
	if normal.LengthSquared() < 1e-6 {
		normal = maths.V3(0, 1, 0)
	}
	normal = normal.Normalize()
	flashSize := float32(0.24)
	if surface == SurfaceFloor {
		flashSize = 0.18
	}
	// Bright flash.
	s.addParticle(particle{
		pos: point.Add(normal.Scale(0.04)), sizeA: flashSize, sizeB: flashSize * 0.4, life: 0.06, maxLife: 0.06,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellFlash, additive: true,
	})
	sparkCount := 6
	bias := float32(0.9)
	if surface == SurfaceFloor {
		sparkCount = 3
		bias = 1.15
	} else if surface == SurfaceCeiling {
		sparkCount = 4
		bias = 1.0
	}
	for i := 0; i < sparkCount; i++ {
		dir := normal.Add(maths.V3(s.randRange(-bias, bias), s.randRange(-0.45, 0.9), s.randRange(-bias, bias))).Normalize()
		spd := s.randRange(2.5, 7)
		s.addParticle(particle{
			pos: point.Add(normal.Scale(0.05)), vel: dir.Scale(spd),
			gravity: 9, drag: 1.2, sizeA: s.randRange(0.08, 0.15), sizeB: 0.02,
			life: s.randRange(0.18, 0.4), maxLife: 0.4,
			colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellSpark, additive: true,
			rot: float32(math.Atan2(float64(dir.Y), float64(dir.X))),
		})
	}
	// Hot embers: more on hard surfaces, a couple of small ones on floors.
	emberCol := [4]float32{1.0, 0.52, 0.18, 0.95}
	emberCount := 3
	if surface == SurfaceFloor {
		emberCount = 2
	}
	for i := 0; i < emberCount; i++ {
		dir := normal.Add(maths.V3(s.randRange(-1.0, 1.0), s.randRange(-0.2, 1.1), s.randRange(-1.0, 1.0))).Normalize()
		s.addParticle(particle{
			pos: point.Add(normal.Scale(0.06)), vel: dir.Scale(s.randRange(1.2, 3.2)),
			gravity: 2.4, drag: 2.2, sizeA: s.randRange(0.05, 0.1), sizeB: 0.02,
			life: s.randRange(0.45, 0.9), maxLife: 0.9,
			colA: emberCol, colB: [4]float32{0.7, 0.12, 0.02, 0}, cell: CellEmber, additive: true,
		})
	}
	// Smoke or dust puff.
	if surface == SurfaceFloor {
		dust := [4]float32{0.52, 0.50, 0.46, 0.36}
		for i := 0; i < 3; i++ {
			off := maths.V3(s.randRange(-0.12, 0.12), 0.06, s.randRange(-0.12, 0.12))
			s.addParticle(particle{
				pos: point.Add(off), vel: normal.Scale(s.randRange(0.3, 0.9)).Add(maths.V3(s.randRange(-0.4, 0.4), 0, s.randRange(-0.4, 0.4))),
				drag: 2.6, sizeA: 0.18, sizeB: s.randRange(0.45, 0.68), life: s.randRange(0.4, 0.65), maxLife: 0.65,
				colA: dust, colB: [4]float32{0.48, 0.46, 0.43, 0}, cell: CellDust, additive: false,
				rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.7, 0.7),
			})
		}
		// Small debris chips.
		debrisCol := [4]float32{0.14, 0.13, 0.12, 0.85}
		for i := 0; i < 3; i++ {
			dir := normal.Add(maths.V3(s.randRange(-0.9, 0.9), s.randRange(0.3, 1.2), s.randRange(-0.9, 0.9))).Normalize()
			s.addParticle(particle{
				pos: point.Add(normal.Scale(0.06)), vel: dir.Scale(s.randRange(1.4, 3.0)),
				gravity: 9.5, drag: 0.4, sizeA: s.randRange(0.05, 0.08), sizeB: 0.035,
				life: s.randRange(0.4, 0.7), maxLife: 0.7,
				colA: debrisCol, colB: [4]float32{debrisCol[0], debrisCol[1], debrisCol[2], 0},
				cell: CellDebris, additive: false, rot: s.randRange(0, 6.28), rotVel: s.randRange(-5, 5),
			})
		}
	} else {
		smoke := [4]float32{0.45, 0.47, 0.52, 0.28}
		s.addParticle(particle{
			pos: point.Add(normal.Scale(0.08)), vel: normal.Scale(0.45),
			drag: 2.2, sizeA: 0.22, sizeB: 0.55, life: 0.45, maxLife: 0.45,
			colA: smoke, colB: [4]float32{0.4, 0.42, 0.46, 0}, cell: CellSmoke, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.7, 0.7),
		})
	}
	// Single primary laser burn decal oriented along the shot direction.
	if normal.Y > -0.95 {
		floor := surface == SurfaceFloor
		var cells [2]uint8
		sizeMin, sizeMax := float32(0.34), float32(0.46)
		if floor {
			cells = [2]uint8{CellLaserFloorA, CellLaserFloorB}
			sizeMin, sizeMax = 0.30, 0.40
		} else {
			cells = [2]uint8{CellLaserMetalA, CellLaserMetalB}
		}
		cell := cells[int(s.randRange(0, 2))%2]
		rot := s.randRange(0, 6.28)
		stretch := float32(1.0)
		if incidentDir.LengthSquared() > 1e-8 {
			incident := incidentDir.Normalize()
			tangent := incident.Sub(normal.Scale(incident.Dot(normal)))
			if tangent.LengthSquared() > 1e-6 {
				tangent = tangent.Normalize()
				// Match the tangent basis used in Build() for surface decals.
				ref := maths.V3(0, 1, 0)
				if math.Abs(float64(normal.Y)) > 0.9 {
					ref = maths.V3(1, 0, 0)
				}
				t := ref.Cross(normal).Normalize()
				b := normal.Cross(t).Normalize()
				rot = float32(math.Atan2(float64(tangent.Dot(b)), float64(tangent.Dot(t)))) + s.randRange(-0.16, 0.16)
				grazing := 1 - float32(math.Abs(float64(incident.Dot(normal))))
				if grazing < 0 {
					grazing = 0
				}
				stretch = 1.12 + grazing*1.05 + s.randRange(-0.05, 0.08)
				if stretch > 2.2 {
					stretch = 2.2
				}
			}
		}
		s.addDecal(decal{
			pos: point, normal: normal,
			size: s.randRange(sizeMin, sizeMax), stretch: stretch, rot: rot,
			cell: cell, col: [4]float32{1, 1, 1, 0.86}, life: 26,
		})
	}
	lightIntensity := float32(1.6)
	if surface == SurfaceFloor {
		lightIntensity = 1.0
	}
	s.AddLight(point.Add(normal.Scale(0.15)), [3]float32{col[0], col[1], col[2]}, 6, lightIntensity, 0.09)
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

// TelegraphRing marks an incoming enemy attack on the ground with a
// surface-aligned warning ring.
func (s *System) TelegraphRing(pos, normal maths.Vec3, size, life float32, col [4]float32) {
	if normal.LengthSquared() < 1e-6 {
		normal = maths.V3(0, 1, 0)
	}
	if life <= 0 {
		life = 0.7
	}
	s.addDecal(decal{
		pos: pos, normal: normal.Normalize(), size: size * 0.5, rot: 0,
		cell: CellTelegraph, col: col, life: life, maxLife: life,
	})
}

// LandingDust emits a soft dust ring when an actor lands.
func (s *System) LandingDust(pos maths.Vec3, col [4]float32, strength float32) {
	if strength < 0 {
		strength = 0
	}
	if strength > 1 {
		strength = 1
	}
	if col[3] == 0 {
		col = [4]float32{0.58, 0.55, 0.5, 0.34}
	}
	s.addParticle(particle{
		pos: pos.Add(maths.V3(0, 0.08, 0)), sizeA: 0.35 + 0.35*strength, sizeB: 1.1 + 0.8*strength,
		life: 0.34 + 0.12*strength, maxLife: 0.46, colA: col, colB: [4]float32{col[0], col[1], col[2], 0},
		cell: CellDust, additive: false, rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.5, 0.5),
	})
	count := 3
	if strength > 0.6 {
		count = 6
	}
	for i := 0; i < count; i++ {
		ang := s.randRange(0, 2*math.Pi)
		spd := s.randRange(0.7, 1.8) * (0.6 + 0.4*strength)
		s.addParticle(particle{
			pos:  pos.Add(maths.V3(s.randRange(-0.2, 0.2), 0.1, s.randRange(-0.2, 0.2))),
			vel:  maths.V3(float32(math.Cos(float64(ang)))*spd, s.randRange(0.25, 0.8), float32(math.Sin(float64(ang)))*spd),
			drag: 2.6, sizeA: 0.18, sizeB: s.randRange(0.45, 0.7), life: s.randRange(0.35, 0.6), maxLife: 0.6,
			colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellDust, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.6, 0.6),
		})
	}
}

// AcidSpit launches a glowing acid glob along a short ballistic arc with a
// trail and an impact splash.
func (s *System) AcidSpit(origin, target maths.Vec3, col [4]float32) {
	delta := target.Sub(origin)
	dist := delta.Length()
	if dist < 0.05 {
		return
	}
	flight := dist / 18.0
	if flight < 0.1 {
		flight = 0.1
	}
	if flight > 0.34 {
		flight = 0.34
	}
	g := float32(7.5)
	vel := maths.V3(delta.X/flight, (delta.Y+0.5*g*flight*flight)/flight, delta.Z/flight)
	s.addParticle(particle{
		pos: origin, vel: vel, gravity: g, drag: 0.4,
		sizeA: 0.22, sizeB: 0.16, life: flight, maxLife: flight,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0.8}, cell: CellDroplet, additive: true,
	})
	// Trail droplets distributed along the arc.
	steps := 5
	for i := 1; i <= steps; i++ {
		t := float32(i) / float32(steps+1) * flight
		p := origin.Add(maths.V3(vel.X*t, vel.Y*t-0.5*g*t*t, vel.Z*t))
		s.addParticle(particle{
			pos: p, vel: maths.V3(s.randRange(-0.3, 0.3), s.randRange(-0.1, 0.35), s.randRange(-0.3, 0.3)),
			gravity: 1.5, drag: 1.5, sizeA: 0.13, sizeB: 0.03, life: 0.22, maxLife: 0.22,
			colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellDroplet, additive: true,
		})
	}
	// Splash and lingering puddle glow at the target.
	s.addParticle(particle{
		pos: target, sizeA: 0.4, sizeB: 0.65, life: 0.28, maxLife: 0.28,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellAcid, additive: true,
	})
	s.AddLight(target, [3]float32{col[0], col[1], col[2]}, 5.5, 1.3, 0.16)
}

// BiteSlash emits a quick crescent flash for Garg melee bites.
func (s *System) BiteSlash(pos maths.Vec3, col [4]float32) {
	s.addParticle(particle{
		pos: pos, sizeA: 0.55, sizeB: 0.85, life: 0.14, maxLife: 0.14,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellSlash, additive: true,
		rot: s.randRange(-0.8, 0.8),
	})
	s.addParticle(particle{
		pos: pos, sizeA: 0.3, sizeB: 0.2, life: 0.09, maxLife: 0.09,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellGlow, additive: true,
	})
}

// SpawnMote emits a single slow ambient mote (dust or tunnel mist wisp).
func (s *System) SpawnMote(center maths.Vec3, radius float32, col [4]float32) {
	ang := s.randRange(0, 2*math.Pi)
	r := radius * float32(math.Sqrt(float64(s.rand())))
	pos := center.Add(maths.V3(
		float32(math.Cos(float64(ang)))*r,
		s.randRange(-1.0, 1.2),
		float32(math.Sin(float64(ang)))*r,
	))
	life := s.randRange(3.0, 5.5)
	s.addParticle(particle{
		pos: pos, vel: maths.V3(s.randRange(-0.12, 0.12), s.randRange(0.02, 0.14), s.randRange(-0.12, 0.12)),
		drag: 0.1, sizeA: s.randRange(0.06, 0.1), sizeB: s.randRange(0.12, 0.2),
		life: life, maxLife: life, colA: col, colB: [4]float32{col[0], col[1], col[2], 0},
		cell: CellWisp, additive: false, rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.2, 0.2),
	})
}

// SpawnShockRing emits a sharp expanding shockwave ring.
func (s *System) SpawnShockRing(pos maths.Vec3, col [4]float32, size, life float32) {
	s.addParticle(particle{
		pos: pos, sizeA: size * 0.15, sizeB: size, life: life, maxLife: life,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellShockwave, additive: true,
	})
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
	s.time += dt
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

func appendQuad(dst []Vertex, a, b, c, d maths.Vec3, u0, v0, u1, v1 float32, col [4]float32, params [2]float32) []Vertex {
	uvA := [2]float32{u0, v0}
	uvB := [2]float32{u1, v0}
	uvC := [2]float32{u1, v1}
	uvD := [2]float32{u0, v1}
	return append(dst,
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col, params},
		Vertex{[3]float32{b.X, b.Y, b.Z}, uvB, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col, params},
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col, params},
		Vertex{[3]float32{d.X, d.Y, d.Z}, uvD, col, params},
	)
}

func appendQuads(dst []Vertex, a, b, c, d maths.Vec3, u0, vA, u1, vB float32, col [4]float32, params [2]float32) []Vertex {
	uvA := [2]float32{u0, vA}
	uvB := [2]float32{u1, vA}
	uvC := [2]float32{u1, vB}
	uvD := [2]float32{u0, vB}
	return append(dst,
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col, params},
		Vertex{[3]float32{b.X, b.Y, b.Z}, uvB, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col, params},
		Vertex{[3]float32{a.X, a.Y, a.Z}, uvA, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uvC, col, params},
		Vertex{[3]float32{d.X, d.Y, d.Z}, uvD, col, params},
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
// additive and alpha vertex batches for this frame. Alpha geometry is sorted
// back-to-front so smoke and decals layer consistently.
func (s *System) Build(cameraPos, cameraRight, cameraUp maths.Vec3) {
	if s == nil {
		return
	}
	s.Additive = s.Additive[:0]
	s.Alpha = s.Alpha[:0]

	type alphaQuad struct {
		center maths.Vec3
		verts  [6]Vertex
	}
	alphaQuads := make([]alphaQuad, 0, len(s.decals)+len(s.blobs)+64)
	addAlpha := func(center maths.Vec3, a, b, c, d maths.Vec3, u0, v0, u1, v1 float32, col [4]float32, params [2]float32) {
		quad := appendQuad(nil, a, b, c, d, u0, v0, u1, v1, col, params)
		var verts [6]Vertex
		copy(verts[:], quad)
		alphaQuads = append(alphaQuads, alphaQuad{center: center, verts: verts})
	}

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
		addAlpha(center, p0, p1, p2, p3, u0, v0, u1, v1, col, [2]float32{0, 0.03})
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
		stretch := d.stretch
		if stretch < 1 {
			stretch = 1
		}
		ax := t.Scale(cs).Add(b.Scale(sn)).Scale(d.size * stretch)
		ay := b.Scale(cs).Sub(t.Scale(sn)).Scale(d.size / float32(math.Sqrt(float64(stretch))))
		center := d.pos.Add(n.Scale(0.018))
		col := d.col
		if d.maxLife > 0 && d.maxLife <= 1.5 {
			col[3] *= d.life / d.maxLife
		} else if d.maxLife > 0 && d.life < 1.5 {
			col[3] *= d.life / 1.5
		}
		u0, v0, u1, v1 := cellUV(d.cell)
		p0 := center.Sub(ax).Sub(ay)
		p1 := center.Add(ax).Sub(ay)
		p2 := center.Add(ax).Add(ay)
		p3 := center.Sub(ax).Add(ay)
		addAlpha(center, p0, p1, p2, p3, u0, v0, u1, v1, col, [2]float32{0, 0.025})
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
			s.Additive = appendQuad(s.Additive, a, b, c, d, u0, v0, u1, v1, col, [2]float32{0, 0.02})
		} else {
			addAlpha(p.pos, a, b, c, d, u0, v0, u1, v1, col, [2]float32{0.45, 0.08})
		}
	}

	if len(alphaQuads) > 1 {
		sort.SliceStable(alphaQuads, func(i, j int) bool {
			di := alphaQuads[i].center.Sub(cameraPos).LengthSquared()
			dj := alphaQuads[j].center.Sub(cameraPos).LengthSquared()
			return di > dj
		})
	}
	for _, q := range alphaQuads {
		s.Alpha = append(s.Alpha, q.verts[:]...)
	}

	// Beams (additive), built as tapered segments with a travelling energy
	// pulse so tracers feel alive instead of flat quads.
	for _, b := range s.beams {
		dir := b.end.Sub(b.start)
		length := dir.Length()
		if length < 1e-4 {
			continue
		}
		dir = dir.Scale(1 / length)
		mid := b.start.Add(b.end).Scale(0.5)
		view := cameraPos.Sub(mid)
		sideDir := dir.Cross(view)
		if sideDir.LengthSquared() < 1e-8 {
			sideDir = cameraRight
		}
		sideDir = sideDir.Normalize()
		t := 1 - b.life/b.maxLife
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		u0, v0, u1, v1 := cellUV(CellBeam)
		const segments = 4
		pulsePos := float32(math.Mod(float64(s.time*16.0), 1.8)) - 0.4
		for i := 0; i < segments; i++ {
			f0 := float32(i) / segments
			f1 := float32(i+1) / segments
			p0 := b.start.Add(dir.Scale(length * f0))
			p1 := b.start.Add(dir.Scale(length * f1))
			w0 := b.width * (0.5 - 0.22*f0)
			w1 := b.width * (0.5 - 0.22*f1)
			col := b.col
			segMid := (f0 + f1) * 0.5
			pulse := 0.82 + 0.55*float32(math.Exp(-math.Pow(float64(segMid-pulsePos)*5.0, 2)))
			col[0] *= pulse
			col[1] *= pulse
			col[2] *= pulse
			col[3] *= (1 - t) * (1 - t)
			va := v0 + (v1-v0)*f0
			vb := v0 + (v1-v0)*f1
			a := p0.Sub(sideDir.Scale(w0))
			bb := p0.Add(sideDir.Scale(w0))
			c := p1.Add(sideDir.Scale(w1))
			d := p1.Sub(sideDir.Scale(w1))
			s.Additive = appendQuads(s.Additive, a, bb, c, d, u0, va, u1, vb, col, [2]float32{0, 0.05})
		}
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
