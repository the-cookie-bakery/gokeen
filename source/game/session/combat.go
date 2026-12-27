package session

import (
	"math"

	"gokeen/engine/ecs"
	"gokeen/engine/mathematics"
	"gokeen/game/components"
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

type shotSegment struct {
	origin   maths.Vec3
	dir      maths.Vec3
	point    maths.Vec3
	normal   maths.Vec3
	target   ActorID
	headshot bool
	hitWorld bool
}

func (s *Session) fireHitscan(a *Actor) {
	const maxPortalJumps = 4
	origin := a.Eye()
	dir := AimDirection(a.Yaw, a.Pitch)
	remaining := a.Weapon.Range
	var segments []shotSegment
	var finalTarget *Actor
	finalPoint := origin
	finalDir := dir
	finalHeadshot := false

	for jumps := 0; ; jumps++ {
		nearest := remaining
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
		for _, t := range s.actorList() {
			if !t.Alive || t == a {
				continue
			}
			if !t.Team.Enemy(a.Team) && s.friendlyFire == false {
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

		// A shot crosses a portal only when its aperture is the nearest thing
		// along the ray. This mirrors the player's aperture-plane crossing and
		// rotates both the ray direction and its entry offset through the pair.
		var portalDoor *components.Door
		portalT := float32(0)
		if jumps < maxPortalJumps {
			s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {
				if d.Kind != components.DoorTransport || d.DestPos == nil {
					return
				}
				t, ok := rayPortalAperture(origin, dir, d)
				if !ok || t > remaining || t >= nearest {
					return
				}
				if portalDoor == nil || t < portalT {
					portalDoor = d
					portalT = t
				}
			})
		}

		if portalDoor != nil {
			d := portalDoor
			entry := origin.Add(dir.Scale(portalT))
			segments = append(segments, shotSegment{origin: origin, dir: dir, point: entry})
			remaining -= portalT
			if remaining <= 0.01 {
				finalTarget, finalPoint, finalDir, finalHeadshot = nil, entry, dir, false
				break
			}
			exitCenter := d.DestPos.Add(maths.V3(0, d.Volume.Y*0.5, 0))
			exitPoint := exitCenter.Add(TransformPortalDirection(entry.Sub(d.Position), d.Yaw, d.DestYaw))
			newDir := TransformPortalDirection(dir, d.Yaw, d.DestYaw)
			if newDir.LengthSquared() < 1e-8 {
				finalTarget, finalPoint, finalDir, finalHeadshot = nil, entry, dir, false
				break
			}
			dir = newDir.Normalize()
			origin = exitPoint.Add(dir.Scale(0.02))
			remaining -= 0.02
			continue
		}

		point := origin.Add(dir.Scale(nearest))
		seg := shotSegment{
			origin: origin, dir: dir, point: point, normal: normal,
			headshot: headshot, hitWorld: hitWorld,
		}
		if target != nil {
			seg.target = target.ID
		} else if hitWorld {
			seg.normal = normal
		}
		segments = append(segments, seg)
		finalTarget, finalPoint, finalDir, finalHeadshot = target, point, dir, headshot
		break
	}

	if len(segments) == 1 {
		seg := segments[0]
		s.events = append(s.events, Event{
			Tick: s.tick, Type: EventShot, Actor: a.ID, Target: seg.target, Slot: a.Owner, Team: a.Team,
			Origin: seg.origin, Direction: seg.dir, Point: seg.point, Normal: seg.normal, Headshot: seg.headshot,
		})
	} else if len(segments) > 0 {
		// The first segment owns muzzle flash/recoil; later segments are pure
		// beams that continue from each portal exit (the last may end on a hit).
		first := segments[0]
		s.events = append(s.events, Event{
			Tick: s.tick, Type: EventShot, Actor: a.ID, Slot: a.Owner, Team: a.Team,
			Origin: first.origin, Direction: first.dir, Point: first.point,
		})
		for i := 1; i < len(segments); i++ {
			seg := segments[i]
			ev := Event{
				Tick: s.tick, Type: EventShotBeam, Actor: a.ID, Slot: a.Owner, Team: a.Team,
				Origin: seg.origin, Direction: seg.dir, Point: seg.point,
			}
			if i == len(segments)-1 {
				ev.Target = seg.target
				ev.Headshot = seg.headshot
				ev.Normal = seg.normal
			}
			s.events = append(s.events, ev)
		}
	}
	if finalTarget == nil {
		return
	}
	damage := float32(a.Weapon.Damage)
	if finalHeadshot {
		damage *= a.Weapon.HeadMultiplier
	}
	s.applyDamage(finalTarget, a, int(math.Round(float64(damage))), finalHeadshot, finalPoint, finalDir)
}

// rayPortalAperture intersects a ray with a portal doorway's opening plane.
func rayPortalAperture(origin, dir maths.Vec3, d *components.Door) (float32, bool) {
	if d == nil || d.Volume.X <= 0 || d.Volume.Y <= 0 {
		return 0, false
	}
	forward := maths.V3(float32(math.Sin(float64(d.Yaw))), 0, -float32(math.Cos(float64(d.Yaw))))
	denom := dir.Dot(forward)
	if math.Abs(float64(denom)) < 1e-5 {
		return 0, false
	}
	t := d.Position.Sub(origin).Dot(forward) / denom
	if t <= 0.02 {
		return 0, false
	}
	point := origin.Add(dir.Scale(t))
	right := maths.V3(float32(math.Cos(float64(d.Yaw))), 0, float32(math.Sin(float64(d.Yaw))))
	rel := point.Sub(d.Position)
	if math.Abs(float64(rel.Dot(right))) > float64(d.Volume.X*0.5) {
		return 0, false
	}
	if math.Abs(float64(rel.Y)) > float64(d.Volume.Y*0.5) {
		return 0, false
	}
	return t, true
}

// applyDamage deals damage, emits hit/kill events, updates the team score, and
// schedules a respawn. Friendly fire is ignored by callers and re-checked here.
func (s *Session) applyDamage(target, attacker *Actor, damage int, headshot bool, point, direction maths.Vec3) int {
	if target == nil || !target.Alive || damage <= 0 || attacker == nil {
		return 0
	}
	if target == attacker {
		return 0
	}
	if !target.Team.Enemy(attacker.Team) && s.friendlyFire == false {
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
		target.Momentum = maths.Vec3{}
		target.SupportVelocity = maths.Vec3{}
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
