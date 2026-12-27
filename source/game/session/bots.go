package session

import (
	"math"

	"gokeen/engine/mathematics"
)

func (s *Session) nearestEnemy(a *Actor) *Actor {
	var best *Actor
	bestDist := float32(math.Inf(1))
	for _, t := range s.actorList() {
		if !t.Alive || !t.Team.Enemy(a.Team) {
			continue
		}
		d := t.Position.Sub(a.Position)
		dist := d.X*d.X + d.Z*d.Z + d.Y*d.Y*0.5
		if dist < bestDist {
			bestDist = dist
			best = t
		}
	}
	return best
}

func (s *Session) botCommand(a *Actor, dt float32) Command {
	target := s.nearestEnemy(a)
	if target == nil {
		a.Focus = 0
		// Still wind down a charge if the last target died.
		return s.idleBotCommand(a, dt)
	}
	a.Focus = target.ID
	toTarget := target.Position.Sub(a.Position)
	dx, dz := toTarget.X, toTarget.Z
	distHoriz := float32(math.Sqrt(float64(dx*dx + dz*dz)))
	dy := target.Position.Y - a.Position.Y
	targetYaw := float32(math.Atan2(float64(dx), float64(-dz)))

	switch a.Kind {
	case KindGarg:
		return s.gargCommand(a, target, targetYaw, distHoriz, dy, dt)
	case KindYorp:
		if distHoriz <= YorpAttackRange*0.82 && absf(dy) < 1.4 {
			return Command{Yaw: targetYaw}
		}
		desired := s.botNavDirection(a, target, dt)
		return botMoveCommand(targetYaw, desired)
	case KindVorticon:
		if distHoriz <= VorticonAttackRange-1.0 && absf(dy) < 2.5 && s.hasClearShot(a.Eye(), target.Center(), distHoriz) {
			return Command{Yaw: targetYaw}
		}
		desired := s.botNavDirection(a, target, dt)
		return botMoveCommand(targetYaw, desired)
	default:
		return Command{Yaw: a.Yaw}
	}
}

func (s *Session) idleBotCommand(a *Actor, dt float32) Command {
	if a.Kind != KindGarg || a.Charge == ChargeNone {
		return Command{Yaw: a.Yaw}
	}
	switch a.Charge {
	case ChargeWindup:
		a.ChargeTimer -= dt
		if a.ChargeTimer <= 0 {
			a.Charge = ChargeDashing
			a.ChargeTimer = GargChargeTime
			a.ChargeHit = false
		}
	case ChargeDashing:
		a.ChargeTimer -= dt
		if a.ChargeTimer <= 0 {
			s.endCharge(a)
		}
	case ChargeRecover:
		a.ChargeTimer -= dt
		if a.ChargeTimer <= 0 {
			a.Charge = ChargeNone
			a.ChargeTimer = 0
		}
	}
	return Command{Yaw: a.Yaw}
}

func (s *Session) gargCommand(a *Actor, target *Actor, targetYaw, distHoriz, dy, dt float32) Command {
	switch a.Charge {
	case ChargeWindup:
		a.ChargeTimer -= dt
		if target == nil || !target.Alive {
			a.Charge = ChargeNone
			a.ChargeTimer = 0
			return Command{Yaw: a.Yaw}
		}
		if a.ChargeTimer <= 0 {
			a.Charge = ChargeDashing
			a.ChargeTimer = GargChargeTime
			a.ChargeHit = false
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventChargeDash, Actor: a.ID, Target: target.ID,
				Team: a.Team, Direction: a.ChargeDir, Point: a.Position,
			})
		}
		return Command{Yaw: a.Yaw}
	case ChargeDashing:
		a.ChargeTimer -= dt
		if a.ChargeTimer <= 0 {
			s.endCharge(a)
		}
		return Command{Yaw: a.Yaw}
	case ChargeRecover:
		a.ChargeTimer -= dt
		if a.ChargeTimer <= 0 {
			a.Charge = ChargeNone
			a.ChargeTimer = 0
		}
		return Command{Yaw: a.Yaw}
	}

	// Start a telegraphed straight-line dash when a Keen is in clear sight.
	if a.AttackCooldown <= 0 && distHoriz >= GargChargeMin && distHoriz <= GargChargeRange && absf(dy) <= 1.6 {
		dir := maths.V3(dxOf(target.Position.Sub(a.Position)), 0, dzOf(target.Position.Sub(a.Position)))
		if dir.LengthSquared() > 1e-6 {
			dir = dir.Normalize()
			if s.hasClearShot(a.Eye(), target.Center(), distHoriz) {
				a.Charge = ChargeWindup
				a.ChargeTimer = GargChargeWindup
				a.ChargeDir = dir
				a.ChargeHit = false
				a.Velocity.X = 0
				a.Velocity.Z = 0
				a.Yaw = YawFromDirection(dir)
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventChargeStart, Actor: a.ID, Target: target.ID,
					Team: a.Team, Direction: dir, Point: a.Position,
				})
				return Command{Yaw: a.Yaw}
			}
		}
	}

	// Bite when already in melee reach.
	if distHoriz <= GargBiteRange*0.82 && absf(dy) < 1.6 {
		return Command{Yaw: targetYaw}
	}
	desired := s.botNavDirection(a, target, dt)
	return botMoveCommand(targetYaw, desired)
}

func dxOf(v maths.Vec3) float32 { return v.X }
func dzOf(v maths.Vec3) float32 { return v.Z }

func (s *Session) hasClearShot(from, to maths.Vec3, _ float32) bool {
	if s.World == nil {
		return true
	}
	delta := to.Sub(from)
	dist := delta.Length()
	if dist < 0.05 {
		return true
	}
	dir := delta.Scale(1 / dist)
	_, blocked := s.World.Raycast(maths.NewRay(from, dir), dist-0.2)
	return !blocked
}

func botMoveCommand(yaw float32, desired maths.Vec3) Command {
	if desired.LengthSquared() < 1e-8 {
		return Command{Yaw: yaw}
	}
	desired = desired.Normalize()
	sy := float32(math.Sin(float64(yaw)))
	cy := float32(math.Cos(float64(yaw)))
	forward := maths.V3(sy, 0, -cy)
	right := maths.V3(cy, 0, sy)
	return Command{
		Forward: desired.Dot(forward),
		Strafe:  desired.Dot(right),
		Yaw:     yaw,
	}
}

// botNavDirection returns the horizontal direction toward the next waypoint
// on the collision-derived navigation grid. It falls back to direct steering
// when no grid or path is available.
func (s *Session) botNavDirection(a *Actor, target *Actor, dt float32) maths.Vec3 {
	direct := target.Position.Sub(a.Position)
	direct.Y = 0
	if direct.LengthSquared() > 1e-6 {
		direct = direct.Normalize()
	}
	nav := s.navGridFor(a.Kind)
	if nav == nil || len(nav.nodes) == 0 {
		return direct
	}
	moved := a.Position.Sub(a.lastProgress)
	moved.Y = 0
	if moved.Length() > 0.05 {
		a.lastProgress = a.Position
		a.stuckTimer = 0
	} else {
		a.stuckTimer += dt
	}
	if a.stuckTimer > 1.2 {
		a.path = nil
		a.repathTimer = 0
		a.stuckTimer = 0
		a.lastProgress = a.Position
	}
	targetMoved := target.Position.Sub(a.pathTarget)
	targetMoved.Y = 0
	if target.ID != a.lastTarget || targetMoved.Length() > 1.5 {
		a.repathTimer = 0
	}
	a.repathTimer -= dt
	if len(a.path) == 0 || a.repathTimer <= 0 {
		a.path = nav.path(a.Position, target.Position)
		a.pathNode = 0
		a.pathTarget = target.Position
		a.lastTarget = target.ID
		a.repathTimer = 0.5
	}
	if len(a.path) == 0 {
		return direct
	}
	for a.pathNode < len(a.path) {
		p := nav.nodes[a.path[a.pathNode]].pos
		dx, dz := p.X-a.Position.X, p.Z-a.Position.Z
		if dx*dx+dz*dz < 0.42*0.42 && absf(p.Y-a.Position.Y) < 1.0 {
			a.pathNode++
			continue
		}
		break
	}
	if a.pathNode >= len(a.path) {
		return direct
	}
	p := nav.nodes[a.path[a.pathNode]].pos
	d := maths.V3(p.X-a.Position.X, 0, p.Z-a.Position.Z)
	if d.LengthSquared() < 1e-6 {
		return direct
	}
	return d.Normalize()
}

func (s *Session) resolveAlienAttacks() {
	for _, a := range s.actorList() {
		if !a.Alive || a.Owner >= 0 || a.Kind == KindKeen {
			continue
		}
		p := profiles[a.Kind]
		if a.Kind == KindGarg && a.Charge == ChargeDashing {
			if !a.ChargeHit {
				for _, t := range s.actorList() {
					if !t.Alive || !t.Team.Enemy(a.Team) || !verticalOverlap(a, t) {
						continue
					}
					dx, dz := t.Position.X-a.Position.X, t.Position.Z-a.Position.Z
					reach := p.Radius + profiles[t.Kind].Radius + 0.45
					if dx*dx+dz*dz <= reach*reach {
						s.events = append(s.events, Event{
							Tick: s.tick, Type: EventChargeImpact, Actor: a.ID, Target: t.ID,
							Team: a.Team, Point: t.Center(), Direction: t.Center().Sub(a.Center()).Normalize(),
						})
						s.applyDamage(t, a, GargChargeDamage, false, t.Center(), t.Center().Sub(a.Center()).Normalize())
						a.ChargeHit = true
						s.endCharge(a)
						break
					}
				}
			}
			continue
		}
		if a.Kind == KindGarg && a.Charge != ChargeNone {
			continue
		}
		if a.AttackCooldown > 0 {
			continue
		}
		target := s.nearestEnemy(a)
		if target == nil || !verticalOverlap(a, target) {
			continue
		}
		a.Focus = target.ID
		dx, dz := target.Position.X-a.Position.X, target.Position.Z-a.Position.Z
		dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		switch a.Kind {
		case KindYorp:
			if dist <= YorpAttackRange {
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventYorpAttack, Actor: a.ID, Target: target.ID,
					Team: a.Team, Origin: a.Center(), Direction: target.Center().Sub(a.Center()).Normalize(),
					Point: target.Center(),
				})
				s.applyDamage(target, a, YorpAttackDamage, false, target.Center(), target.Center().Sub(a.Center()).Normalize())
				a.AttackCooldown = YorpAttackDelay
			}
		case KindGarg:
			if dist <= GargBiteRange {
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventGargBite, Actor: a.ID, Target: target.ID,
					Team: a.Team, Origin: a.Center(), Direction: target.Center().Sub(a.Center()).Normalize(),
					Point: target.Center(),
				})
				s.applyDamage(target, a, GargBiteDamage, false, target.Center(), target.Center().Sub(a.Center()).Normalize())
				a.AttackCooldown = GargBiteDelay
			}
		case KindVorticon:
			if dist <= VorticonAttackRange && s.hasClearShot(a.Eye(), target.Center(), dist) {
				origin := a.Eye()
				point := target.Center()
				dir := point.Sub(origin)
				if dir.LengthSquared() > 1e-6 {
					dir = dir.Normalize()
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventShot, Actor: a.ID, Target: target.ID,
					Team: a.Team, Origin: origin, Direction: dir, Point: point,
				})
				s.applyDamage(target, a, VorticonAttackDamage, false, point, dir)
				a.AttackCooldown = VorticonAttackDelay
			}
		}
	}
}

func verticalOverlap(a, b *Actor) bool {
	pa, pb := profiles[a.Kind], profiles[b.Kind]
	return a.Position.Y < b.Position.Y+pb.Height && b.Position.Y < a.Position.Y+pa.Height
}
