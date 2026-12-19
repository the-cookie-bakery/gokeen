package session

import (
	"math"

	"gokeen/engine/mathematics"
)

func (s *Session) updateHumanWeapon(a *Actor, fire, reload bool) {
	if a.Weapon.Magazine <= 0 {
		return
	}
	canReload := a.Ammo != 0 && a.Magazine < a.Weapon.Magazine
	if reload && !a.Reloading && canReload {
		s.startReload(a)
	}
	if fire && !a.Reloading && a.FireCooldown <= 0 {
		if a.Magazine <= 0 {
			if canReload {
				s.startReload(a)
			} else if a.FireCooldown <= 0 {
				a.FireCooldown = 0.25
				s.events = append(s.events, Event{Tick: s.tick, Type: EventEmpty, Actor: a.ID, Slot: a.Owner})
			}
			return
		}
		a.Magazine--
		a.FireCooldown = a.Weapon.FireInterval
		s.fireHitscan(a)
		if a.Magazine == 0 && a.Ammo != 0 && !a.Reloading {
			s.startReload(a)
		}
	}
}

func (s *Session) startReload(a *Actor) {
	if a.Reloading || a.Magazine >= a.Weapon.Magazine || a.Ammo == 0 {
		return
	}
	a.Reloading = true
	a.ReloadTimer = a.Weapon.ReloadTime
	s.events = append(s.events, Event{Tick: s.tick, Type: EventReloadStart, Actor: a.ID, Slot: a.Owner})
}

func (s *Session) fillMagazine(a *Actor) {
	need := a.Weapon.Magazine - a.Magazine
	if need <= 0 {
		return
	}
	if a.Ammo < 0 {
		a.Magazine = a.Weapon.Magazine
		return
	}
	take := need
	if take > a.Ammo {
		take = a.Ammo
	}
	a.Magazine += take
	a.Ammo -= take
}

func (s *Session) fireHitscan(a *Actor) {
	origin := a.Eye()
	dir := AimDirection(a.Yaw, a.Pitch)
	nearest := a.Weapon.Range
	hitWorld := false
	var normal maths.Vec3
	if s.World != nil {
		if hit, ok := s.World.Raycast(maths.NewRay(origin, dir), nearest); ok {
			nearest = hit.Distance
			hitWorld = true
			normal = hit.Normal
		}
	}
	var target *Actor
	headshot := false
	for _, t := range s.actors {
		if !t.Alive || !t.Team.Enemy(a.Team) {
			continue
		}
		dist, head, ok := rayActor(origin, dir, t, nearest)
		if !ok || dist >= nearest {
			continue
		}
		nearest = dist
		target = t
		headshot = head
		hitWorld = false
		normal = dir.Scale(-1)
	}
	point := origin.Add(dir.Scale(nearest))
	var shotTarget ActorID
	if target != nil {
		shotTarget = target.ID
	}
	var shotNormal maths.Vec3
	if hitWorld {
		shotNormal = normal
	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: EventShot, Actor: a.ID, Target: shotTarget, Slot: a.Owner, Team: a.Team,
		Origin: origin, Direction: dir, Point: point, Normal: shotNormal, Headshot: headshot,
	})
	if target == nil {
		return
	}
	damage := float32(a.Weapon.Damage)
	if headshot {
		damage *= a.Weapon.HeadMultiplier
	}
	s.applyDamage(target, a, int(math.Round(float64(damage))), headshot, point, dir)
}

// applyDamage deals damage, emits hit/kill events, updates the team score, and
// schedules a respawn. Friendly fire is ignored by callers and re-checked here.
func (s *Session) applyDamage(target, attacker *Actor, damage int, headshot bool, point, direction maths.Vec3) int {
	if target == nil || !target.Alive || damage <= 0 || attacker == nil {
		return 0
	}
	if !target.Team.Enemy(attacker.Team) {
		return 0
	}
	if target.SpawnProtection > 0 {
		return 0
	}
	actual := damage
	if actual > target.Health {
		actual = target.Health
	}
	target.Health -= actual
	target.HitFlash = 0.16
	target.LastAttacker = attacker.ID
	if point.LengthSquared() == 0 {
		point = target.Center()
	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: EventHit, Actor: attacker.ID, Target: target.ID,
		Slot: attacker.Owner, Team: attacker.Team, Amount: actual, Headshot: headshot,
		Point: point, Direction: direction, Normal: direction,
	})
	if target.Health <= 0 {
		target.Health = 0
		target.Alive = false
		target.RespawnTimer = target.Profile().RespawnTime
		target.Velocity = maths.Vec3{}
		target.Charge = ChargeNone
		target.ChargeTimer = 0
		target.ChargeHit = false
		target.Reloading = false
		target.ReloadTimer = 0
		target.Focus = 0
		target.path = nil
		s.score[attacker.Team]++
		s.events = append(s.events, Event{
			Tick: s.tick, Type: EventKill, Actor: attacker.ID, Target: target.ID,
			Slot: attacker.Owner, Team: attacker.Team, Amount: actual, Headshot: headshot,
			Score: s.score[attacker.Team], Point: target.Position, Direction: direction, Normal: direction,
		})
		if s.winner == TeamNone && s.Config.ScoreLimit > 0 && s.score[attacker.Team] >= s.Config.ScoreLimit {
			s.winner = attacker.Team
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventMatchWon, Team: s.winner, Score: s.score[attacker.Team],
			})
		}
	}
	return actual
}

func rayActor(origin, dir maths.Vec3, a *Actor, maxDist float32) (float32, bool, bool) {
	p := profiles[a.Kind]
	hitRadius := p.Radius * 0.75
	aPoint := a.Position.Add(mathsV3(0, p.Radius, 0))
	bPoint := a.Position.Add(mathsV3(0, p.Height-p.Radius*0.9, 0))
	bodyDist, bodyOK := rayVerticalCapsule(origin, dir, aPoint, bPoint, hitRadius, maxDist)
	headCenter := a.Position.Add(mathsV3(0, p.HeadHeight, 0))
	headDist, headOK := raySphere(origin, dir, headCenter, p.HeadRadius)
	if bodyOK && bodyDist > maxDist {
		bodyOK = false
	}
	if headOK && headDist > maxDist {
		headOK = false
	}
	if !bodyOK && !headOK {
		return 0, false, false
	}
	if headOK && (!bodyOK || headDist <= bodyDist+0.02) {
		return headDist, true, true
	}
	return bodyDist, false, true
}

func raySphere(origin, dir, center maths.Vec3, radius float32) (float32, bool) {
	oc := origin.Sub(center)
	b := oc.Dot(dir)
	c := oc.Dot(oc) - radius*radius
	disc := b*b - c
	if disc < 0 {
		return 0, false
	}
	sq := float32(math.Sqrt(float64(disc)))
	t := -b - sq
	if t < 0 {
		t = -b + sq
	}
	if t < 0 {
		return 0, false
	}
	return t, true
}

func rayVerticalCapsule(origin, dir, a, b maths.Vec3, radius float32, maxDist float32) (float32, bool) {
	best := float32(math.Inf(1))
	// Infinite vertical cylinder clipped to the capsule's segment span.
	aa := dir.X*dir.X + dir.Z*dir.Z
	if aa > 1e-8 {
		ox, oz := origin.X-a.X, origin.Z-a.Z
		bb := 2 * (ox*dir.X + oz*dir.Z)
		cc := ox*ox + oz*oz - radius*radius
		disc := bb*bb - 4*aa*cc
		if disc >= 0 {
			sq := float32(math.Sqrt(float64(disc)))
			for _, t := range []float32{(-bb - sq) / (2 * aa), (-bb + sq) / (2 * aa)} {
				if t < 0 || t > best || t > maxDist {
					continue
				}
				y := origin.Y + dir.Y*t
				if y >= a.Y && y <= b.Y {
					best = t
				}
			}
		}
	}
	for _, center := range []maths.Vec3{a, b} {
		if t, ok := raySphere(origin, dir, center, radius); ok && t < best && t <= maxDist {
			best = t
		}
	}
	if math.IsInf(float64(best), 1) {
		return 0, false
	}
	return best, true
}
