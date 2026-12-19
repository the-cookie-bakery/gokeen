package fx

import (
	"math"
	"sort"

	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
)

const (
	MaxBloodDrops  = 320
	MaxBloodDecals = 220
	bloodGravity   = 11.5
)

// BloodVertex is consumed by the lit blood decal pipeline. It is deliberately
// separate from Vertex so existing particle pipelines keep their layout.
type BloodVertex struct {
	Pos    [3]float32
	Normal [3]float32
	UV     [2]float32
	Color  [4]float32 // rgb = species tint, a = coverage
	Params [4]float32 // x = wetness, y = dryness, z/w reserved
}

type bloodDrop struct {
	pos, vel     maths.Vec3
	radius       float32
	color        [3]float32
	age, life    float32
	gravityScale float32
}

type bloodStain struct {
	pos, normal      maths.Vec3
	axisU, axisV     maths.Vec3
	width, height    float32
	anchorU, anchorV float32
	startW, startH   float32
	cell             uint8
	color            [3]float32
	alpha            float32
	wetness          float32
	age, life        float32
	growTime         float32
}

// UpdateBlood advances droplets and stain ageing, converting droplets that hit
// the collision mesh into persistent surface-aligned splatter. world may be nil
// in headless tests; droplets then simply expire without leaving decals.
func (s *System) UpdateBlood(dt float32, world *physics.Mesh) {
	if s == nil || dt <= 0 {
		return
	}
	if dt > 0.05 {
		dt = 0.05
	}

	kept := s.bloodDrops[:0]
	for _, d := range s.bloodDrops {
		old := d.pos
		d.age += dt
		if d.age >= d.life {
			continue
		}
		d.vel.Y -= bloodGravity * d.gravityScale * dt
		// Air drag is light so larger drops keep their momentum.
		d.vel = d.vel.Scale(float32(math.Exp(-0.35 * float64(dt))))
		next := d.pos.Add(d.vel.Scale(dt))
		if world != nil {
			delta := next.Sub(old)
			dist := delta.Length()
			if dist > 1e-5 {
				ray := maths.NewRay(old, delta.Scale(1/dist))
				if hit, ok := world.Raycast(ray, dist); ok && hit.Normal.LengthSquared() > 1e-5 {
					s.spawnDropStain(hit.Point, hit.Normal, d)
					continue
				}
			}
		}
		d.pos = next
		if d.pos.Y < -40 {
			continue
		}
		kept = append(kept, d)
	}
	s.bloodDrops = kept

	keptStains := s.blood[:0]
	for _, st := range s.blood {
		st.age += dt
		if st.age >= st.life {
			continue
		}
		keptStains = append(keptStains, st)
	}
	s.blood = keptStains
}

func (s *System) addBloodDrop(d bloodDrop) {
	if len(s.bloodDrops) >= MaxBloodDrops {
		copy(s.bloodDrops, s.bloodDrops[1:])
		s.bloodDrops = s.bloodDrops[:len(s.bloodDrops)-1]
	}
	s.bloodDrops = append(s.bloodDrops, d)
}

func (s *System) addBloodStain(st bloodStain) {
	if len(s.blood) >= MaxBloodDecals {
		// Evict the oldest stain. Pools are the largest and most readable
		// marks, so prefer evicting something other than an established pool.
		evict := 0
		for i := range s.blood {
			if s.blood[i].cell < BloodCellPool1 || s.blood[i].cell > BloodCellPool2 {
				evict = i
				break
			}
		}
		copy(s.blood[evict:], s.blood[evict+1:])
		s.blood = s.blood[:len(s.blood)-1]
	}
	s.blood = append(s.blood, st)
}

func bloodTint(col [4]float32, f float32) [3]float32 {
	return [3]float32{
		minf(1, col[0]*f),
		minf(1, col[1]*f),
		minf(1, col[2]*f),
	}
}

func surfaceAxes(normal, spray maths.Vec3) (n, u, v maths.Vec3) {
	n = normal
	if n.LengthSquared() < 1e-6 {
		n = maths.V3(0, 1, 0)
	}
	n = n.Normalize()
	u = spray.Sub(n.Scale(spray.Dot(n)))
	if u.LengthSquared() < 1e-5 {
		up := maths.V3(0, 1, 0)
		if math.Abs(float64(n.Y)) > 0.85 {
			up = maths.V3(1, 0, 0)
		}
		u = up.Cross(n)
	}
	if u.LengthSquared() < 1e-6 {
		u = maths.V3(1, 0, 0)
	}
	u = u.Normalize()
	v = u.Cross(n)
	if v.LengthSquared() < 1e-6 {
		v = maths.V3(0, 0, 1)
	}
	v = v.Normalize()
	return n, u, v
}

func (s *System) spawnDropStain(point, normal maths.Vec3, d bloodDrop) {
	speed := d.vel.Length()
	n, u, v := surfaceAxes(normal, d.vel)
	vertical := math.Abs(float64(n.Y)) < 0.55
	// Rare slightly larger lobes, mostly small impact stamps.
	scale := float32(1)
	if s.rand() < 0.15 {
		scale = 1.5
	}
	st := bloodStain{
		pos: point, normal: n, axisU: u, axisV: v,
		color: d.color, alpha: s.randRange(0.78, 0.94),
		wetness: s.randRange(0.78, 1.0), life: s.randRange(55, 78),
		age: 0, growTime: s.randRange(0.6, 1.2),
		startW: 0.45, startH: 0.35,
	}
	if vertical && speed > 3.0 && d.radius > 0.024 && s.rand() < 0.52 {
		// Gravity run anchored near the impact point so the streak visually
		// extends downward over its first second.
		cell := uint8(BloodCellRun1)
		if s.rand() < 0.5 {
			cell = BloodCellRun2
		}
		st.cell = cell
		st.width = clampf(d.radius*(9+speed*1.2), 0.28, 0.72) * scale
		st.height = clampf(d.radius*(20+speed*5), 0.55, 1.65) * scale
		st.anchorU, st.anchorV = 0, -0.94
		st.startW, st.startH = 0.82, 0.12
		st.growTime = s.randRange(0.9, 1.7)
		st.life = s.randRange(50, 72)
	} else if vertical {
		cell := uint8(BloodCellSplat1 + int(s.randRange(0, 4)))
		if speed > 3.6 && s.rand() < 0.45 {
			cell = uint8(BloodCellStreak1 + int(s.randRange(0, 4)))
		}
		st.cell = cell
		st.width = clampf(d.radius*(10+speed*1.8), 0.22, 0.95) * scale
		st.height = st.width * s.randRange(0.58, 0.82)
		if cell >= BloodCellStreak1 {
			st.height = st.width * s.randRange(0.22, 0.36)
		}
	} else {
		cell := uint8(BloodCellSplat1 + int(s.randRange(0, 4)))
		if s.rand() < 0.3 {
			cell = uint8(BloodCellSpeck1 + int(s.randRange(0, 4)))
		}
		st.cell = cell
		st.width = clampf(d.radius*(12+speed*1.3), 0.20, 0.85) * scale
		st.height = st.width * s.randRange(0.62, 0.95)
		if cell >= BloodCellSpeck1 {
			st.width *= 0.72
			st.height *= 0.72
		}
	}
	s.addBloodStain(st)
}

func (s *System) spawnPool(world *physics.Mesh, pos maths.Vec3, col [4]float32, big bool, index int) {
	if world == nil {
		return
	}
	off := []struct{ x, z float32 }{{0, 0}, {0.65, 0.25}, {-0.55, 0.4}, {0.22, -0.7}, {-0.75, -0.4}}
	if index >= len(off) {
		return
	}
	ang := s.randRange(0, 2*math.Pi)
	if index > 0 {
		// Rotate the offsets so pools do not appear on a fixed compass layout.
		ca, sa := float32(math.Cos(float64(ang))), float32(math.Sin(float64(ang)))
		ox, oz := off[index].x, off[index].z
		off[index].x = ox*ca - oz*sa
		off[index].z = ox*sa + oz*ca
	}
	rad := float32(0.85)
	if big {
		rad = 1.15
	}
	x := pos.X + off[index].x*rad
	z := pos.Z + off[index].z*rad
	ray := maths.NewRay(maths.V3(x, pos.Y+0.65, z), maths.V3(0, -1, 0))
	hit, ok := world.Raycast(ray, 8)
	if !ok || hit.Normal.Y < 0.55 {
		return
	}
	if hit.Point.Y < pos.Y-4 || hit.Point.Y > pos.Y+2.5 {
		return
	}
	_, u, v := surfaceAxes(hit.Normal, maths.V3(float32(math.Cos(float64(ang))), 0, float32(math.Sin(float64(ang)))))
	size := s.randRange(0.72, 1.0)
	if big {
		size = s.randRange(1.15, 1.65)
		if index > 0 {
			size *= 0.62
		}
	} else if index > 0 {
		size *= 0.55
	}
	cell := uint8(BloodCellPool1)
	if s.rand() < 0.5 {
		cell = BloodCellPool2
	}
	tint := bloodTint(col, s.randRange(0.82, 1.0))
	s.addBloodStain(bloodStain{
		pos: hit.Point, normal: hit.Normal.Normalize(), axisU: u, axisV: v,
		width: size * 1.35, height: size * 1.15,
		anchorU: 0, anchorV: 0, startW: 0.25, startH: 0.25,
		cell: cell, color: tint, alpha: s.randRange(0.9, 0.97),
		wetness: s.randRange(0.9, 1.0), growTime: s.randRange(0.9, 1.6), life: s.randRange(65, 90),
	})
	if big {
		// A few satellite pools give the large death splatter an organic edge.
		for i := 0; i < 2; i++ {
			sa := s.randRange(0, 2*math.Pi)
			dist := s.randRange(0.8, 1.35)
			sx := x + float32(math.Cos(float64(sa)))*dist
			sz := z + float32(math.Sin(float64(sa)))*dist
			sh, ok := world.Raycast(maths.NewRay(maths.V3(sx, pos.Y+0.6, sz), maths.V3(0, -1, 0)), 8)
			if !ok || sh.Normal.Y < 0.55 || sh.Point.Y < pos.Y-4 || sh.Point.Y > pos.Y+2.5 {
				continue
			}
			_, su, sv := surfaceAxes(sh.Normal, maths.V3(float32(math.Cos(float64(sa+1.2))), 0, float32(math.Sin(float64(sa+1.2)))))
			ss := s.randRange(0.3, 0.55)
			s.addBloodStain(bloodStain{
				pos: sh.Point, normal: sh.Normal.Normalize(), axisU: su, axisV: sv,
				width: ss * 1.25, height: ss, startW: 0.35, startH: 0.35,
				cell: uint8(BloodCellPool1 + int(s.randRange(0, 2))), color: tint, alpha: 0.88,
				wetness: 0.95, growTime: 0.8, life: 62,
			})
		}
	}
}

// BloodHit spawns a directional wound spray, fine mist, and a brief flash.
// direction is the travel direction of the projectile that caused the hit, so
// droplets and mist are pushed out along the shot with a natural cone spread.
func (s *System) BloodHit(point, direction maths.Vec3, col [4]float32, headshot bool) {
	if s == nil {
		return
	}
	scale := s.GoreScale
	if scale <= 0 {
		return
	}
	dir := direction
	if dir.LengthSquared() < 1e-6 {
		dir = maths.V3(0, 0.35, -1)
	}
	dir = dir.Normalize()
	right := dir.Cross(maths.V3(0, 1, 0))
	if right.LengthSquared() < 1e-5 {
		right = maths.V3(1, 0, 0)
	}
	right = right.Normalize()
	up := right.Cross(dir).Normalize()

	count := 10
	if headshot {
		count = 18
	}
	count = int(float32(count)*scale + 0.5)
	if count < 2 && scale > 0 {
		count = 2
	}
	spread := float32(0.36)
	if headshot {
		spread = 0.5
	}
	for i := 0; i < count; i++ {
		rv := s.randRange(-spread, spread)
		rv2 := s.randRange(-spread, spread)
		spray := dir.Add(right.Scale(rv)).Add(up.Scale(rv2)).Normalize()
		speed := s.randRange(2.0, 5.8)
		if headshot {
			speed *= 1.15
		}
		radius := s.randRange(0.017, 0.046)
		if s.rand() < 0.14 {
			radius *= 1.5
		}
		s.addBloodDrop(bloodDrop{
			pos:    point.Add(spray.Scale(s.randRange(0.03, 0.12))),
			vel:    spray.Scale(speed).Add(maths.V3(0, s.randRange(-0.15, 0.85), 0)),
			radius: radius, color: bloodTint(col, s.randRange(0.8, 1.06)),
			life: s.randRange(1.1, 2.2), gravityScale: 1,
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
		c[3] = 0.28
		vel := dir.Scale(s.randRange(0.6, 1.7)).Add(maths.V3(s.randRange(-0.5, 0.5), s.randRange(0.05, 0.6), s.randRange(-0.5, 0.5)))
		s.addParticle(particle{
			pos: point.Add(dir.Scale(0.05)).Add(maths.V3(s.randRange(-0.08, 0.08), s.randRange(-0.08, 0.08), s.randRange(-0.08, 0.08))),
			vel: vel, drag: 3.0, sizeA: 0.09, sizeB: s.randRange(0.32, 0.56),
			life: s.randRange(0.22, 0.42), maxLife: 0.42,
			colA: c, colB: [4]float32{c[0], c[1], c[2], 0}, cell: CellMist, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.9, 0.9),
		})
	}
	// A small directional splash on nearby surfaces makes the hit readable
	// even before falling droplets arrive.
	flashCol := flashColor(col, 0.6)
	s.addParticle(particle{
		pos: point, sizeA: 0.20, sizeB: 0.07, life: 0.055, maxLife: 0.055,
		colA: flashCol, colB: [4]float32{flashCol[0], flashCol[1], flashCol[2], 0},
		cell: CellFlash, additive: true,
	})
}

// BloodDeath spawns a large body burst, mist, and growing pools below the
// body. Nearby walls and floor receive additional splatter through the same
// droplet-to-decal path as hits.
func (s *System) BloodDeath(world *physics.Mesh, pos maths.Vec3, col [4]float32, big bool) {
	if s == nil || s.GoreScale <= 0 {
		return
	}
	scale := s.GoreScale
	drops := 24
	mist := 5
	if big {
		drops = 54
		mist = 10
	}
	drops = int(float32(drops)*scale + 0.5)
	mist = int(float32(mist)*scale + 0.5)
	if drops < 3 {
		drops = 3
	}
	if mist < 1 {
		mist = 1
	}
	center := pos.Add(maths.V3(0, 1.0, 0))
	if big {
		center = pos.Add(maths.V3(0, 1.35, 0))
	}
	for i := 0; i < drops; i++ {
		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(0.7, 5.2)
		if big {
			horiz *= 1.2
		}
		vy := s.randRange(1.6, 6.0)
		if big {
			vy *= 1.15
		}
		dir := maths.V3(float32(math.Cos(float64(ang)))*horiz, vy, float32(math.Sin(float64(ang)))*horiz)
		radius := s.randRange(0.02, 0.058)
		if s.rand() < 0.16 {
			radius *= 1.6
			if big {
				radius *= 1.2
			}
		}
		spawn := center.Add(maths.V3(s.randRange(-0.22, 0.22), s.randRange(-0.35, 0.35), s.randRange(-0.22, 0.22)))
		s.addBloodDrop(bloodDrop{
			pos: spawn, vel: dir, radius: radius,
			color: bloodTint(col, s.randRange(0.74, 1.04)),
			life:  s.randRange(1.4, 2.6), gravityScale: 1,
		})
	}
	for i := 0; i < mist; i++ {
		c := col
		c[3] = 0.3
		s.addParticle(particle{
			pos:  center.Add(maths.V3(s.randRange(-0.25, 0.25), s.randRange(-0.3, 0.3), s.randRange(-0.25, 0.25))),
			vel:  maths.V3(s.randRange(-1.1, 1.1), s.randRange(0.2, 1.4), s.randRange(-1.1, 1.1)),
			drag: 2.4, sizeA: 0.24, sizeB: s.randRange(0.7, 1.2), life: s.randRange(0.45, 0.9), maxLife: 0.9,
			colA: c, colB: [4]float32{c[0], c[1], c[2], 0}, cell: CellMist, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.8, 0.8),
		})
	}
	flashCol := flashColor(col, 0.7)
	s.addParticle(particle{
		pos: center, sizeA: 0.55, sizeB: 0.2, life: 0.08, maxLife: 0.08,
		colA: flashCol, colB: [4]float32{flashCol[0], flashCol[1], flashCol[2], 0}, cell: CellFlash, additive: true,
	})
	s.AddLight(center, [3]float32{col[0], col[1], col[2]}, 7, 1.4, 0.14)

	if world == nil {
		return
	}
	// Central pool always; Garg gets a couple of satellites and extra run
	// anchors where possible.
	pools := 1
	if big {
		pools = 3
	} else if s.GoreScale >= 0.75 {
		pools = 2
	}
	for i := 0; i < pools; i++ {
		s.spawnPool(world, pos, col, big, i)
	}
}

// BloodExplode triggers the delayed alien death blast: a large directional
// blood burst, extra fast droplets and mist, gib chunks, shock ring, and
// persistent surface splatter/pools.
func (s *System) BloodExplode(world *physics.Mesh, pos maths.Vec3, col [4]float32, big bool) {
	if s == nil || s.GoreScale <= 0 {
		return
	}
	scale := s.GoreScale
	s.BloodDeath(world, pos, col, big)
	center := pos.Add(maths.V3(0, 1.0, 0))
	if big {
		center = pos.Add(maths.V3(0, 1.35, 0))
	}
	// Additional high-velocity radial droplets for a more violent burst.
	extraDrops := 14
	if big {
		extraDrops = 26
	}
	extraDrops = int(float32(extraDrops)*scale + 0.5)
	for i := 0; i < extraDrops; i++ {
		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.8, 7.8)
		if big {
			horiz *= 1.15
		}
		vy := s.randRange(1.2, 7.2)
		dir := maths.V3(float32(math.Cos(float64(ang)))*horiz, vy, float32(math.Sin(float64(ang)))*horiz)
		s.addBloodDrop(bloodDrop{
			pos: center.Add(maths.V3(s.randRange(-0.3, 0.3), s.randRange(-0.4, 0.4), s.randRange(-0.3, 0.3))),
			vel: dir, radius: s.randRange(0.022, 0.065),
			color: bloodTint(col, s.randRange(0.7, 1.05)),
			life:  s.randRange(1.2, 2.4), gravityScale: 1,
		})
	}
	// Gib chunks: torn organic pieces that tumble, fall under gravity and fade.
	gibCount := 8
	if big {
		gibCount = 14
	}
	gibCount = int(float32(gibCount)*scale + 0.5)
	if gibCount < 2 {
		gibCount = 2
	}
	for i := 0; i < gibCount; i++ {
		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.8, 5.8)
		if big {
			horiz *= 1.2
		}
		vy := s.randRange(2.0, 6.4)
		life := s.randRange(0.9, 1.9)
		if big {
			life *= 1.15
		}
		size := s.randRange(0.13, 0.27)
		if big {
			size *= 1.15
		}
		tint := s.randRange(0.72, 1.0)
		gibCol := [4]float32{col[0] * tint, col[1] * tint, col[2] * tint, 0.96}
		s.addParticle(particle{
			pos:     center.Add(maths.V3(s.randRange(-0.28, 0.28), s.randRange(-0.35, 0.35), s.randRange(-0.28, 0.28))),
			vel:     maths.V3(float32(math.Cos(float64(ang)))*horiz, vy, float32(math.Sin(float64(ang)))*horiz),
			gravity: 9.5, drag: 0.55,
			sizeA: size, sizeB: size * 0.82, life: life, maxLife: life,
			colA: gibCol, colB: [4]float32{col[0] * tint * 0.55, col[1] * tint * 0.55, col[2] * tint * 0.55, 0},
			cell: CellGib, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-7.5, 7.5),
		})
	}
	// Extra lingering mist.
	extraMist := 3
	if big {
		extraMist = 5
	}
	extraMist = int(float32(extraMist)*scale + 0.5)
	for i := 0; i < extraMist; i++ {
		c := col
		c[3] = 0.32
		s.addParticle(particle{
			pos:  center.Add(maths.V3(s.randRange(-0.35, 0.35), s.randRange(-0.35, 0.35), s.randRange(-0.35, 0.35))),
			vel:  maths.V3(s.randRange(-1.8, 1.8), s.randRange(0.3, 1.8), s.randRange(-1.8, 1.8)),
			drag: 2.2, sizeA: 0.28, sizeB: s.randRange(0.8, 1.4), life: s.randRange(0.5, 1.0), maxLife: 1.0,
			colA: c, colB: [4]float32{c[0], c[1], c[2], 0}, cell: CellMist, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-0.9, 0.9),
		})
	}
	// Shock ring and a brief extra light pulse sell the blast.
	ringSize := float32(2.8)
	if big {
		ringSize = 4.0
	}
	s.SpawnShockRing(center, [4]float32{col[0], col[1], col[2], 0.8}, ringSize, 0.26)
	s.SpawnRing(center, [4]float32{col[0] * 1.15, col[1] * 1.15, col[2] * 1.15, 0.7}, ringSize*0.8, 0.32)
	s.AddLight(center, [3]float32{col[0] * 1.2, col[1] * 1.2, col[2] * 1.2}, 9, 2.0, 0.2)
}

// BuildBlood emits lit decal vertices and appends velocity-stretched blood
// droplets to the existing alpha particle batch. Call after Build.
func (s *System) BuildBlood(cameraPos, cameraRight, cameraUp maths.Vec3) {
	if s == nil {
		return
	}
	s.Blood = s.Blood[:0]

	// Stains, sorted back-to-front so overlapping pools and splashes blend
	// predictably without writing depth.
	type sortable struct {
		st bloodStain
		d2 float32
	}
	ordered := make([]sortable, 0, len(s.blood))
	for _, st := range s.blood {
		d := st.pos.Sub(cameraPos)
		ordered = append(ordered, sortable{st: st, d2: d.Dot(d)})
	}
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].d2 > ordered[j].d2 })
	for _, item := range ordered {
		st := item.st
		n := st.normal
		if n.LengthSquared() < 1e-6 {
			continue
		}
		grow := float32(1)
		if st.growTime > 0 {
			t := clampf(st.age/st.growTime, 0, 1)
			grow = 1 - (1-t)*(1-t)*(1-t)
		}
		w := st.width * (st.startW + (1-st.startW)*grow)
		h := st.height * (st.startH + (1-st.startH)*grow)
		center := st.pos.Add(n.Scale(0.022))
		ax := st.axisU.Scale(w * 0.5)
		ay := st.axisV.Scale(h * 0.5)
		// Anchor moves the quad relative to its centre while UVs stay fixed;
		// wall runs keep their top attached as their height grows.
		shift := st.axisU.Scale(st.anchorU * w).Add(st.axisV.Scale(st.anchorV * h))
		base := center.Sub(shift)
		p0 := base.Sub(ax).Sub(ay)
		p1 := base.Add(ax).Sub(ay)
		p2 := base.Add(ax).Add(ay)
		p3 := base.Sub(ax).Add(ay)

		u0, v0, u1, v1 := bloodCellUV(st.cell)
		fade := float32(1)
		if st.life-st.age < 4 {
			fade = clampf((st.life-st.age)/4, 0, 1)
		}
		dry := clampf(st.age/32, 0, 1)
		wet := st.wetness * (1 - 0.82*dry)
		alpha := st.alpha * fade
		col := [4]float32{st.color[0], st.color[1], st.color[2], alpha}
		params := [4]float32{wet, dry, 0, 0}
		normal := [3]float32{n.X, n.Y, n.Z}
		verts := [4]struct {
			p    maths.Vec3
			u, v float32
		}{
			{p0, u0, v0}, {p1, u1, v0}, {p2, u1, v1}, {p3, u0, v1},
		}
		for _, idx := range [6]int{0, 1, 2, 0, 2, 3} {
			vv := verts[idx]
			s.Blood = append(s.Blood, BloodVertex{
				Pos: [3]float32{vv.p.X, vv.p.Y, vv.p.Z}, Normal: normal,
				UV: [2]float32{vv.u, vv.v}, Color: col, Params: params,
			})
		}
	}

	// Droplets are stretched along their screen-space velocity so fast spray
	// reads as streaks and slow drops as rounded beads.
	u0, v0, u1, v1 := cellUV(CellDroplet)
	for _, d := range s.bloodDrops {
		speed := d.vel.Length()
		if speed < 0.05 {
			continue
		}
		vx := d.vel.Dot(cameraRight)
		vy := d.vel.Dot(cameraUp)
		screenLen := float32(math.Sqrt(float64(vx*vx + vy*vy)))
		dirX, dirY := float32(1), float32(0)
		if screenLen > 0.15 {
			dirX, dirY = vx/screenLen, vy/screenLen
		}
		width := d.radius * 2.1
		length := width + clampf(screenLen*0.035, 0, width*3.2)
		// Elongate along the projected velocity; perpendicular axis is narrow.
		along := cameraRight.Scale(dirX).Add(cameraUp.Scale(dirY))
		perp := cameraRight.Scale(-dirY).Add(cameraUp.Scale(dirX))
		ax := along.Scale(length * 0.5)
		ay := perp.Scale(width * 0.5)
		fade := float32(1)
		if d.life-d.age < 0.18 {
			fade = clampf((d.life-d.age)/0.18, 0, 1)
		}
		col := [4]float32{d.color[0], d.color[1], d.color[2], 0.96 * fade}
		p0 := d.pos.Sub(ax).Sub(ay)
		p1 := d.pos.Add(ax).Sub(ay)
		p2 := d.pos.Add(ax).Add(ay)
		p3 := d.pos.Sub(ax).Add(ay)
		s.Alpha = appendQuad(s.Alpha, p0, p1, p2, p3, u0, v0, u1, v1, col, [2]float32{0.12, 0.03})
	}
}

func bloodCellUV(cell uint8) (u0, v0, u1, v1 float32) {
	col := int(cell) % BloodAtlasCols
	row := int(cell) / BloodAtlasCols
	const inset = 1.5
	u0 = (float32(col*BloodCellPixels) + inset) / BloodAtlasSize
	v0 = (float32(row*BloodCellPixels) + inset) / BloodAtlasSize
	u1 = (float32((col+1)*BloodCellPixels) - inset) / BloodAtlasSize
	v1 = (float32((row+1)*BloodCellPixels) - inset) / BloodAtlasSize
	return
}

func clampf(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
