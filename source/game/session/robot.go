package session

import maths "gokeen/engine/mathematics"

const (
	PlasmaSpeed = 17
	PlasmaRange = 20
)

type plasmaBolt struct {
	owner     ActorID
	pos, dir  maths.Vec3
	remaining float32
}

func (s *Session) robotCommand(a *Actor) Command {
	var target *Actor
	nearest := float32(18)
	for _, other := range s.actorList() {
		if !other.Alive || !other.Team.Enemy(a.Team) {
			continue
		}
		dist := a.Eye().Distance(other.Center())
		if dist < nearest && s.hasClearShot(a.Eye(), other.Center(), dist) {
			target, nearest = other, dist
		}
	}
	if target == nil {
		a.Focus, a.burstLeft = 0, 0
		// Alternate between a short patrol and scanning in place.
		phase := (s.time + float32(a.ID)) * 0.25
		if phase-float32(int(phase)) > .7 {
			return Command{Yaw: a.Yaw}
		}
		yaw := a.Yaw
		if s.World != nil {
			if _, blocked := s.World.Raycast(maths.NewRay(a.Center(), maths.QFromAxisAngle(maths.V3(0, 1, 0), -yaw).Rotate(maths.V3(0, 0, -1))), 1.15); blocked {
				yaw += maths.Pi / 2
			}
		}
		return Command{Yaw: yaw, Forward: .65}
	}
	if a.Focus != target.ID+1 {
		// Zero is the unattached sentinel, while player IDs start at zero.
		a.Focus, a.burstLeft = target.ID+1, 0
		if a.AttackCooldown < .6 {
			a.AttackCooldown = .6
		}
	}
	return Command{Yaw: YawFromDirection(target.Position.Sub(a.Position))}
}

func (s *Session) robotAttack(a *Actor) {
	if a.Focus == 0 || a.AttackCooldown > 0 {
		return
	}
	target := s.Actor(a.Focus - 1)
	if target == nil || !target.Alive {
		return
	}
	// Match the offset bore on the right of the turret.
	center := a.Position.Add(maths.V3(0, 1.34, 0))
	offset := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw).Rotate(maths.V3(.405, 0, -.85))
	origin := center.Add(offset)
	if !s.hasClearShot(center, origin, 0) || !s.hasClearShot(origin, target.Center(), 0) {
		return
	}
	dir := target.Center().Sub(origin).Normalize()
	s.plasma = append(s.plasma, plasmaBolt{a.ID, origin, dir, PlasmaRange})
	s.events = append(s.events, Event{Type: EventPlasma, Tick: s.tick, Actor: a.ID, Target: target.ID,
		Team: a.Team, Origin: origin, Direction: dir, Point: target.Center()})
	a.burstLeft++
	a.AttackCooldown = .22
	if a.burstLeft == 3 {
		a.burstLeft, a.AttackCooldown = 0, 1.65
	}
}

// Sweep each tick's segment against the current world and actor positions.
func (s *Session) advancePlasma(dt float32) {
	kept := s.plasma[:0]
	for _, b := range s.plasma {
		source := s.Actor(b.owner)
		if source == nil {
			continue
		}
		step := min(b.remaining, PlasmaSpeed*dt)
		blocked := false
		if s.World != nil {
			if hit, ok := s.World.Raycast(maths.NewRay(b.pos, b.dir), step); ok {
				step, blocked = hit.Distance, true
			}
		}
		var victim *Actor
		for _, t := range s.actorList() {
			if t.Alive && t.Team.Enemy(source.Team) {
				if d, _, ok := rayActor(b.pos, b.dir, t, step); ok && d < step {
					step, victim = d, t
				}
			}
		}
		b.pos = b.pos.Add(b.dir.Scale(step))
		b.remaining -= step
		if victim != nil || blocked {
			ev := Event{Type: EventPlasmaImpact, Tick: s.tick, Actor: b.owner, Point: b.pos, Direction: b.dir}
			if victim != nil {
				ev.Target = victim.ID
				s.applyDamage(victim, source, 8, false, b.pos, b.dir)
			}
			s.events = append(s.events, ev)
		} else if b.remaining > 0 {
			kept = append(kept, b)
		}
	}
	s.plasma = kept
}
