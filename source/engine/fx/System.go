package fx

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"
import "sort"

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

	kept_stains := s.blood[:0]
	for _, st := range s.blood {

		st.age += dt
		if st.age >= st.life {
			continue
		}
		kept_stains = append(kept_stains, st)

	}
	s.blood = kept_stains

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

	} else if vertical == true {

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

func (s *System) spawnPool(world *physics.Mesh, pos maths.Vec3, col [4]float32, is_big bool, index int) {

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
	if is_big == true {
		rad = 1.15
	}
	x := pos.X + off[index].x*rad
	z := pos.Z + off[index].z*rad
	ray := maths.NewRay(maths.V3(x, pos.Y+0.65, z), maths.V3(0, -1, 0))
	hit, ok := world.Raycast(ray, 8)
	if ok == false || hit.Normal.Y < 0.55 {
		return
	}
	if hit.Point.Y < pos.Y-4 || hit.Point.Y > pos.Y+2.5 {
		return
	}
	_, u, v := surfaceAxes(hit.Normal, maths.V3(float32(math.Cos(float64(ang))), 0, float32(math.Sin(float64(ang)))))
	size := s.randRange(0.72, 1.0)
	if is_big == true {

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
	if is_big == true {
		// A few satellite pools give the large death splatter an organic edge.
		for i := 0; i < 2; i++ {

			sa := s.randRange(0, 2*math.Pi)
			dist := s.randRange(0.8, 1.35)
			sx := x + float32(math.Cos(float64(sa)))*dist
			sz := z + float32(math.Sin(float64(sa)))*dist
			sh, ok := world.Raycast(maths.NewRay(maths.V3(sx, pos.Y+0.6, sz), maths.V3(0, -1, 0)), 8)
			if ok == false || sh.Normal.Y < 0.55 || sh.Point.Y < pos.Y-4 || sh.Point.Y > pos.Y+2.5 {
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
func (s *System) BloodHit(point, direction maths.Vec3, col [4]float32, is_headshot bool) {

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
	if is_headshot == true {
		count = 18
	}
	count = int(float32(count)*scale + 0.5)
	if count < 2 && scale > 0 {
		count = 2
	}
	spread := float32(0.36)
	if is_headshot == true {
		spread = 0.5
	}
	for i := 0; i < count; i++ {

		rv := s.randRange(-spread, spread)
		rv2 := s.randRange(-spread, spread)
		spray := dir.Add(right.Scale(rv)).Add(up.Scale(rv2)).Normalize()
		speed := s.randRange(2.0, 5.8)
		if is_headshot == true {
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

	mist_n := 2
	if is_headshot == true {
		mist_n = 4
	}
	mist_n = int(float32(mist_n)*scale + 0.5)
	if mist_n < 1 {
		mist_n = 1
	}
	for i := 0; i < mist_n; i++ {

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
	flash_col := flashColor(col, 0.6)
	s.addParticle(particle{
		pos: point, sizeA: 0.20, sizeB: 0.07, life: 0.055, maxLife: 0.055,
		colA: flash_col, colB: [4]float32{flash_col[0], flash_col[1], flash_col[2], 0},
		cell: CellFlash, additive: true,
	})

}

// BloodDeath spawns a large body burst, mist, and growing pools below the
// body. Nearby walls and floor receive additional splatter through the same
// droplet-to-decal path as hits.
func (s *System) BloodDeath(world *physics.Mesh, pos maths.Vec3, col [4]float32, is_big bool) {

	if s == nil || s.GoreScale <= 0 {
		return
	}
	scale := s.GoreScale
	drops := 24
	mist := 5
	if is_big == true {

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
	if is_big == true {
		center = pos.Add(maths.V3(0, 1.35, 0))
	}
	for i := 0; i < drops; i++ {

		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(0.7, 5.2)
		if is_big == true {
			horiz *= 1.2
		}
		vy := s.randRange(1.6, 6.0)
		if is_big == true {
			vy *= 1.15
		}
		dir := maths.V3(float32(math.Cos(float64(ang)))*horiz, vy, float32(math.Sin(float64(ang)))*horiz)
		radius := s.randRange(0.02, 0.058)
		if s.rand() < 0.16 {

			radius *= 1.6
			if is_big == true {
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
	flash_col := flashColor(col, 0.7)
	s.addParticle(particle{
		pos: center, sizeA: 0.55, sizeB: 0.2, life: 0.08, maxLife: 0.08,
		colA: flash_col, colB: [4]float32{flash_col[0], flash_col[1], flash_col[2], 0}, cell: CellFlash, additive: true,
	})
	s.AddLight(center, [3]float32{col[0], col[1], col[2]}, 7, 1.4, 0.14)

	if world == nil {
		return
	}
	// Central pool always; Garg gets a couple of satellites and extra run
	// anchors where possible.
	pools := 1
	if is_big == true {
		pools = 3
	} else if s.GoreScale >= 0.75 {
		pools = 2
	}
	for i := 0; i < pools; i++ {
		s.spawnPool(world, pos, col, is_big, i)
	}

}

// BloodExplode triggers the delayed alien death blast: a large directional
// blood burst, extra fast droplets and mist, gib chunks, shock ring, and
// persistent surface splatter/pools.
func (s *System) BloodExplode(world *physics.Mesh, pos maths.Vec3, col [4]float32, is_big bool) {

	if s == nil || s.GoreScale <= 0 {
		return
	}
	scale := s.GoreScale
	s.BloodDeath(world, pos, col, is_big)
	center := pos.Add(maths.V3(0, 1.0, 0))
	if is_big == true {
		center = pos.Add(maths.V3(0, 1.35, 0))
	}
	// Additional high-velocity radial droplets for a more violent burst.
	extra_drops := 14
	if is_big == true {
		extra_drops = 26
	}
	extra_drops = int(float32(extra_drops)*scale + 0.5)
	for i := 0; i < extra_drops; i++ {

		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.8, 7.8)
		if is_big == true {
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
	gib_count := 8
	if is_big == true {
		gib_count = 14
	}
	gib_count = int(float32(gib_count)*scale + 0.5)
	if gib_count < 2 {
		gib_count = 2
	}
	for i := 0; i < gib_count; i++ {

		ang := s.randRange(0, 2*math.Pi)
		horiz := s.randRange(1.8, 5.8)
		if is_big == true {
			horiz *= 1.2
		}
		vy := s.randRange(2.0, 6.4)
		life := s.randRange(0.9, 1.9)
		if is_big == true {
			life *= 1.15
		}
		size := s.randRange(0.13, 0.27)
		if is_big == true {
			size *= 1.15
		}
		tint := s.randRange(0.72, 1.0)
		gib_col := [4]float32{col[0] * tint, col[1] * tint, col[2] * tint, 0.96}
		s.addParticle(particle{
			pos:     center.Add(maths.V3(s.randRange(-0.28, 0.28), s.randRange(-0.35, 0.35), s.randRange(-0.28, 0.28))),
			vel:     maths.V3(float32(math.Cos(float64(ang)))*horiz, vy, float32(math.Sin(float64(ang)))*horiz),
			gravity: 9.5, drag: 0.55,
			sizeA: size, sizeB: size * 0.82, life: life, maxLife: life,
			colA: gib_col, colB: [4]float32{col[0] * tint * 0.55, col[1] * tint * 0.55, col[2] * tint * 0.55, 0},
			cell: CellGib, additive: false,
			rot: s.randRange(0, 6.28), rotVel: s.randRange(-7.5, 7.5),
		})

	}
	// Extra lingering mist.
	extra_mist := 3
	if is_big == true {
		extra_mist = 5
	}
	extra_mist = int(float32(extra_mist)*scale + 0.5)
	for i := 0; i < extra_mist; i++ {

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
	ring_size := float32(2.8)
	if is_big == true {
		ring_size = 4.0
	}
	s.SpawnShockRing(center, [4]float32{col[0], col[1], col[2], 0.8}, ring_size, 0.26)
	s.SpawnRing(center, [4]float32{col[0] * 1.15, col[1] * 1.15, col[2] * 1.15, 0.7}, ring_size*0.8, 0.32)
	s.AddLight(center, [3]float32{col[0] * 1.2, col[1] * 1.2, col[2] * 1.2}, 9, 2.0, 0.2)

}

// BuildBlood emits lit decal vertices and appends velocity-stretched blood
// droplets to the existing alpha particle batch. Call after Build.
func (s *System) BuildBlood(camera_pos, camera_right, camera_up maths.Vec3) {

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

		d := st.pos.Sub(camera_pos)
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
		vx := d.vel.Dot(camera_right)
		vy := d.vel.Dot(camera_up)
		screen_len := float32(math.Sqrt(float64(vx*vx + vy*vy)))
		dir_x, dir_y := float32(1), float32(0)
		if screen_len > 0.15 {
			dir_x, dir_y = vx/screen_len, vy/screen_len
		}
		width := d.radius * 2.1
		length := width + clampf(screen_len*0.035, 0, width*3.2)
		// Elongate along the projected velocity; perpendicular axis is narrow.
		along := camera_right.Scale(dir_x).Add(camera_up.Scale(dir_y))
		perp := camera_right.Scale(-dir_y).Add(camera_up.Scale(dir_x))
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

type System struct {
	particles      []particle
	decals         []decal
	beams          []beam
	lights         []lightPulse
	blobs          []blobShadow
	bloodDrops     []bloodDrop
	blood          []bloodStain
	Additive       []Vertex
	Alpha          []Vertex
	Blood          []BloodVertex
	overlay        []Vertex
	overlayBeams   []OverlayBeam
	overlaySprites []OverlaySprite
	rng            uint64
	time           float32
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
func (s *System) WorldImpactDirectional(point, normal, incident_dir maths.Vec3, col [4]float32, surface Surface) {

	if normal.LengthSquared() < 1e-6 {
		normal = maths.V3(0, 1, 0)
	}
	normal = normal.Normalize()
	flash_size := float32(0.24)
	if surface == SurfaceFloor {
		flash_size = 0.18
	}
	// Bright flash.
	s.addParticle(particle{
		pos: point.Add(normal.Scale(0.04)), sizeA: flash_size, sizeB: flash_size * 0.4, life: 0.06, maxLife: 0.06,
		colA: col, colB: [4]float32{col[0], col[1], col[2], 0}, cell: CellFlash, additive: true,
	})
	spark_count := 6
	bias := float32(0.9)
	if surface == SurfaceFloor {

		spark_count = 3
		bias = 1.15

	} else if surface == SurfaceCeiling {

		spark_count = 4
		bias = 1.0

	}
	for i := 0; i < spark_count; i++ {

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
	ember_col := [4]float32{1.0, 0.52, 0.18, 0.95}
	ember_count := 3
	if surface == SurfaceFloor {
		ember_count = 2
	}
	for i := 0; i < ember_count; i++ {

		dir := normal.Add(maths.V3(s.randRange(-1.0, 1.0), s.randRange(-0.2, 1.1), s.randRange(-1.0, 1.0))).Normalize()
		s.addParticle(particle{
			pos: point.Add(normal.Scale(0.06)), vel: dir.Scale(s.randRange(1.2, 3.2)),
			gravity: 2.4, drag: 2.2, sizeA: s.randRange(0.05, 0.1), sizeB: 0.02,
			life: s.randRange(0.45, 0.9), maxLife: 0.9,
			colA: ember_col, colB: [4]float32{0.7, 0.12, 0.02, 0}, cell: CellEmber, additive: true,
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
		debris_col := [4]float32{0.14, 0.13, 0.12, 0.85}
		for i := 0; i < 3; i++ {

			dir := normal.Add(maths.V3(s.randRange(-0.9, 0.9), s.randRange(0.3, 1.2), s.randRange(-0.9, 0.9))).Normalize()
			s.addParticle(particle{
				pos: point.Add(normal.Scale(0.06)), vel: dir.Scale(s.randRange(1.4, 3.0)),
				gravity: 9.5, drag: 0.4, sizeA: s.randRange(0.05, 0.08), sizeB: 0.035,
				life: s.randRange(0.4, 0.7), maxLife: 0.7,
				colA: debris_col, colB: [4]float32{debris_col[0], debris_col[1], debris_col[2], 0},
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
		size_min, size_max := float32(0.34), float32(0.46)
		if floor == true {

			cells = [2]uint8{CellLaserFloorA, CellLaserFloorB}
			size_min, size_max = 0.30, 0.40

		} else {
			cells = [2]uint8{CellLaserMetalA, CellLaserMetalB}
		}
		cell := cells[int(s.randRange(0, 2))%2]
		rot := s.randRange(0, 6.28)
		stretch := float32(1.0)
		if incident_dir.LengthSquared() > 1e-8 {

			incident := incident_dir.Normalize()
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
			size: s.randRange(size_min, size_max), stretch: stretch, rot: rot,
			cell: cell, col: [4]float32{1, 1, 1, 0.86}, life: 26,
		})

	}
	light_intensity := float32(1.6)
	if surface == SurfaceFloor {
		light_intensity = 1.0
	}
	s.AddLight(point.Add(normal.Scale(0.15)), [3]float32{col[0], col[1], col[2]}, 6, light_intensity, 0.09)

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

	kept_d := s.decals[:0]
	for _, d := range s.decals {

		d.life -= dt
		if d.life <= 0 {
			continue
		}
		kept_d = append(kept_d, d)

	}
	s.decals = kept_d

	kept_b := s.beams[:0]
	for _, b := range s.beams {

		b.life -= dt
		if b.life <= 0 {
			continue
		}
		kept_b = append(kept_b, b)

	}
	s.beams = kept_b

	kept_l := s.lights[:0]
	for _, l := range s.lights {

		l.life -= dt
		if l.life <= 0 {
			continue
		}
		kept_l = append(kept_l, l)

	}
	s.lights = kept_l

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
// SetOverlay replaces the persistent per-frame additive triangle geometry.
// Portal view FX clones inherit the overlay and build their own camera-space
// vertex batch from it.
func (s *System) SetOverlay(verts []Vertex) {

	if s == nil {
		return
	}
	s.overlay = append(s.overlay[:0], verts...)

}

// SetOverlayBeams replaces the persistent camera-facing additive beams.
func (s *System) SetOverlayBeams(beams []OverlayBeam) {

	if s == nil {
		return
	}
	s.overlayBeams = append(s.overlayBeams[:0], beams...)

}

func (s *System) SetOverlaySprites(sprites []OverlaySprite) {
	s.overlaySprites = append(s.overlaySprites[:0], sprites...)
}

func (s *System) Build(camera_pos, camera_right, camera_up maths.Vec3) {

	if s == nil {
		return
	}
	s.Additive = s.Additive[:0]
	s.Alpha = s.Alpha[:0]

	type alphaQuad struct {
		center maths.Vec3
		verts  [6]Vertex
	}
	alpha_quads := make([]alphaQuad, 0, len(s.decals)+len(s.blobs)+64)
	add_alpha := func(center maths.Vec3, a, b, c, d maths.Vec3, u0, v0, u1, v1 float32, col [4]float32, params [2]float32) {

		quad := appendQuad(nil, a, b, c, d, u0, v0, u1, v1, col, params)
		var verts [6]Vertex
		copy(verts[:], quad)
		alpha_quads = append(alpha_quads, alphaQuad{center: center, verts: verts})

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
		add_alpha(center, p0, p1, p2, p3, u0, v0, u1, v1, col, [2]float32{0, 0.03})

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
		add_alpha(center, p0, p1, p2, p3, u0, v0, u1, v1, col, [2]float32{0, 0.025})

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
		rx := camera_right.Scale(cs).Add(camera_up.Scale(sn)).Scale(size)
		uy := camera_up.Scale(cs).Sub(camera_right.Scale(sn)).Scale(size)
		u0, v0, u1, v1 := cellUV(p.cell)
		a := p.pos.Sub(rx).Sub(uy)
		b := p.pos.Add(rx).Sub(uy)
		c := p.pos.Add(rx).Add(uy)
		d := p.pos.Sub(rx).Add(uy)
		if p.additive == true {
			s.Additive = appendQuad(s.Additive, a, b, c, d, u0, v0, u1, v1, col, [2]float32{0, 0.02})
		} else {
			add_alpha(p.pos, a, b, c, d, u0, v0, u1, v1, col, [2]float32{0.45, 0.08})
		}

	}

	for _, sprite := range s.overlaySprites {

		center := sprite.Center
		rx, uy := camera_right.Scale(sprite.Radius), camera_up.Scale(sprite.Radius)
		u0, v0, u1, v1 := cellUV(sprite.Cell)
		add_alpha(center, center.Sub(rx).Sub(uy), center.Add(rx).Sub(uy), center.Add(rx).Add(uy), center.Sub(rx).Add(uy), u0, v0, u1, v1, [4]float32{1, 1, 1, 1}, [2]float32{0, .02})

	}
	if len(alpha_quads) > 1 {
		sort.SliceStable(alpha_quads, func(i, j int) bool {

			di := alpha_quads[i].center.Sub(camera_pos).LengthSquared()
			dj := alpha_quads[j].center.Sub(camera_pos).LengthSquared()
			return di > dj

		})
	}
	for _, q := range alpha_quads {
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
		view := camera_pos.Sub(mid)
		side_dir := dir.Cross(view)
		if side_dir.LengthSquared() < 1e-8 {
			side_dir = camera_right
		}
		side_dir = side_dir.Normalize()
		t := 1 - b.life/b.maxLife
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		u0, v0, u1, v1 := cellUV(CellBeam)
		const segments = 4
		pulse_pos := float32(math.Mod(float64(s.time*16.0), 1.8)) - 0.4
		for i := 0; i < segments; i++ {

			f0 := float32(i) / segments
			f1 := float32(i+1) / segments
			p0 := b.start.Add(dir.Scale(length * f0))
			p1 := b.start.Add(dir.Scale(length * f1))
			w0 := b.width * (0.5 - 0.22*f0)
			w1 := b.width * (0.5 - 0.22*f1)
			col := b.col
			seg_mid := (f0 + f1) * 0.5
			pulse := 0.82 + 0.55*float32(math.Exp(-math.Pow(float64(seg_mid-pulse_pos)*5.0, 2)))
			col[0] *= pulse
			col[1] *= pulse
			col[2] *= pulse
			col[3] *= (1 - t) * (1 - t)
			va := v0 + (v1-v0)*f0
			vb := v0 + (v1-v0)*f1
			a := p0.Sub(side_dir.Scale(w0))
			bb := p0.Add(side_dir.Scale(w0))
			c := p1.Add(side_dir.Scale(w1))
			d := p1.Sub(side_dir.Scale(w1))
			s.Additive = appendQuads(s.Additive, a, bb, c, d, u0, va, u1, vb, col, [2]float32{0, 0.05})

		}

	}
	for _, b := range s.overlayBeams {

		dir := b.End.Sub(b.Start)
		length := dir.Length()
		if length < 1e-4 {
			continue
		}
		dir = dir.Scale(1 / length)
		mid := b.Start.Add(b.End).Scale(0.5)
		view := camera_pos.Sub(mid)
		side_dir := dir.Cross(view)
		if side_dir.LengthSquared() < 1e-8 {
			side_dir = camera_right
		}
		side_dir = side_dir.Normalize()
		u0, v0, u1, v1 := cellUV(CellBeam)
		const segments = 4
		for i := 0; i < segments; i++ {

			f0 := float32(i) / segments
			f1 := float32(i+1) / segments
			p0 := b.Start.Add(dir.Scale(length * f0))
			p1 := b.Start.Add(dir.Scale(length * f1))
			w0 := b.Width * (0.5 - 0.18*f0)
			w1 := b.Width * (0.5 - 0.18*f1)
			va := v0 + (v1-v0)*f0
			vb := v0 + (v1-v0)*f1
			a := p0.Sub(side_dir.Scale(w0))
			bb := p0.Add(side_dir.Scale(w0))
			c := p1.Add(side_dir.Scale(w1))
			d := p1.Sub(side_dir.Scale(w1))
			s.Additive = appendQuads(s.Additive, a, bb, c, d, u0, va, u1, vb, b.Color, [2]float32{0, 0.05})

		}

	}
	if len(s.overlay) > 0 {
		s.Additive = append(s.Additive, s.overlay...)
	}

}

// ActiveLights returns current transient lights with intensity faded by life.
func (s *System) ActiveLights() []Light {

	if (s == nil || len(s.lights) == 0) == false {

		out := make([]Light, 0, len(s.lights))
		for _, l := range s.lights {

			fade := l.life / l.maxLife
			if fade < 0 {
				fade = 0
			}
			out = append(out, Light{Position: l.pos, Color: l.color, Radius: l.radius, Intensity: l.intensity * fade})

		}
		return out

	} else {
		return nil
	}

}

const (
	MaxParticles = 900
	MaxDecals    = 160
	MaxBeams     = 64
	MaxLights    = 40
)

const (
	SurfaceWall Surface = iota
	SurfaceFloor
	SurfaceCeiling
)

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

// Burn emits a short-lived flame layer along the animated joints. The
// caller controls the emission cadence independently of the display rate.
func (s *System) Burn(points []maths.Vec3, strength float32) {

	if len(points) == 0 {
		return
	}
	for i := 0; i < 18; i++ {

		point := points[min(len(points)-1, int(s.rand()*float32(len(points))))]
		life := s.randRange(.22, .46)
		p := particle{
			pos:   point.Add(maths.V3(s.randRange(-.16, .16), 0, s.randRange(-.16, .16))),
			vel:   maths.V3(s.randRange(-.44, .44), s.randRange(1, 2.4), s.randRange(-.44, .44)),
			sizeA: .62 * strength, sizeB: .08, life: life, maxLife: life,
			colA: [4]float32{1, .4, .045, .93}, colB: [4]float32{1, .04, .008, 0},
			cell: CellFlame, additive: true, rotVel: s.randRange(-.85, .85),
		}
		if i == 0 {

			p.cell = CellSmoke
			p.additive = false
			p.colA = [4]float32{.09, .07, .07, .44}
			p.colB = [4]float32{.25, .25, .25, 0}
			p.sizeB = .9

		} else if i%4 == 0 {

			p.cell = CellSpark
			p.sizeA = .085
			p.vel.Y *= 1.8

		}
		s.addParticle(p)

	}
	s.AddLight(points[len(points)/2], [3]float32{1, .19, .012}, 3, 3*strength, .1)

}

func (s *System) ColdMist(center maths.Vec3) {

	life := s.randRange(.45, .85)
	s.addParticle(particle{
		pos:   center.Add(maths.V3(s.randRange(-.45, .45), 0, s.randRange(-.45, .45))),
		vel:   maths.V3(s.randRange(-.28, .28), s.randRange(.07, .24), .03),
		sizeA: .18, sizeB: .52, life: life, maxLife: life, rotVel: .55,
		colA: [4]float32{.64, .88, 1, .22}, colB: [4]float32{.75, .95, 1, 0}, cell: CellMist,
	})

}

func (s *System) ShatterIce(center, size maths.Vec3) {

	for i := 0; i < 48; i++ {

		dir := maths.V3(s.randRange(-1, 1), s.randRange(-1, 1), s.randRange(-1, 1))
		life := s.randRange(.25, .68)
		s.addParticle(particle{
			pos: center.Add(maths.V3(dir.X*size.X, dir.Y*size.Y, dir.Z*size.Z).Scale(.5)),
			vel: dir.Scale(3).Add(maths.V3(0, 1.5, 0)), gravity: 13,
			sizeA: s.randRange(.09, .27), sizeB: .015, life: life, maxLife: life,
			colA: [4]float32{.78, .96, 1, 1}, colB: [4]float32{.21, .68, 1, 0},
			cell: CellIceShard, rotVel: s.randRange(-12, 12),
		})

	}
	s.SpawnDust(center, [4]float32{.62, .92, 1, .6}, 18)

}
