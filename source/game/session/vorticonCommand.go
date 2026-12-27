package session

func (s *Session) vorticonCommand(a, target *Actor, yaw, distance, dy, dt float32) Command {
	reach := float32(VorticonSlashRange * .8)
	switch a.Kind {
	case KindVorticonGrunt:
		reach = VorticonAttackRange - 1
	case KindVorticonWoman:
		reach = VorticonSpitRange - 1
	}
	if distance <= reach && absf(dy) < 1.4 && s.hasClearShot(a.Eye(), target.Center(), distance) {
		return Command{Yaw: yaw}
	}
	cmd := botMoveCommand(yaw, s.botNavDirection(a, target, dt))
	if !a.Grounded || a.leapCooldown > 0 {
		return cmd
	}
	switch a.Kind {
	case KindVorticonGuard:
		cmd.Jump = distance < 5 && (dy > .65 || distance > 3.8)
	case KindVorticonNinja:
		cmd.Jump = distance > 2.4 && distance < 5.3 && s.hasClearShot(a.Eye(), target.Center(), distance)
		if cmd.Jump {
			cmd.Forward, cmd.Strafe = 1, 0
		}
	}
	if cmd.Jump {
		a.leapCooldown = 1.6
	}
	return cmd
}

func (s *Session) vorticonAttack(a, target *Actor, distance float32) {
	reach, damage, delay := float32(VorticonSlashRange), 18, float32(.95)
	event := EventVorticonSlash
	switch a.Kind {
	case KindVorticonGrunt:
		reach, damage, delay, event = VorticonAttackRange, VorticonAttackDamage, VorticonAttackDelay, EventShot
	case KindVorticonNinja:
		damage, delay = 14, .62
	case KindVorticonWoman:
		reach, damage, delay, event = VorticonSpitRange, 7, 2.1, EventVorticonSpit
	}
	origin, point := a.Eye(), target.Center()
	delta := point.Sub(origin)
	if event != EventVorticonSlash {
		distance = delta.Length()
	}
	if distance > reach || !s.hasClearShot(origin, point, distance) {
		return
	}
	dir := delta.Normalize()
	s.events = append(s.events, Event{
		Tick: s.tick, Type: event, Actor: a.ID, Target: target.ID, Team: a.Team,
		Origin: origin, Direction: dir, Point: point,
	})
	a.AttackCooldown = delay
	if s.applyDamage(target, a, damage, false, point, dir) > 0 && target.Alive && event == EventVorticonSpit {
		target.burnSource, target.burnTicks, target.burnTimer = a.ID, 4, .45
	}
}

// Burns are authoritative. Only damage and particle events travel over the wire.
func (s *Session) tickBurn(a *Actor, dt float32) {
	source := s.Actor(a.burnSource)
	if !a.Alive || source == nil {
		a.burnTicks = 0
		return
	}
	a.burnTimer -= dt
	for a.burnTimer <= 0 && a.burnTicks > 0 && a.Alive {
		a.burnTicks--
		a.burnTimer += .45
		point := a.Center()
		if s.applyDamage(a, source, 3, false, point, point.Sub(source.Center()).Normalize()) > 0 {
			s.events = append(s.events, Event{Tick: s.tick, Type: EventBurn, Actor: source.ID, Target: a.ID, Point: point})
		}
	}
}
