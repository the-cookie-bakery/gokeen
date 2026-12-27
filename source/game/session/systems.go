package session

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/script"

// tickState holds per-tick transient state passed between session systems.
type tickState struct {
	dt            float32
	cmds          []Command
	firing        []bool
	reload        []bool
	blockedCharge []bool
	prevPositions []maths.Vec3
}

// TimersSystem ticks cooldowns, reload timers, and respawns.
type TimersSystem struct{ session *Session }

func (s *TimersSystem) Name() string { return "timers" }
func (s *TimersSystem) Order() int   { return 10 }
func (s *TimersSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepTimers(dt)
}

// AmbientSystem updates stale focus targets and alien vocalizations.
type AmbientSystem struct{ session *Session }

func (s *AmbientSystem) Name() string { return "ambient" }
func (s *AmbientSystem) Order() int   { return 20 }
func (s *AmbientSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepAmbient(dt)
}

// CommandSystem converts human input and bot brains into per-actor commands.
type CommandSystem struct{ session *Session }

func (s *CommandSystem) Name() string { return "commands" }
func (s *CommandSystem) Order() int   { return 30 }
func (s *CommandSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepCommands(dt)
}

// ElevatorSystem advances kinematic platforms.
type ElevatorSystem struct{ session *Session }

func (s *ElevatorSystem) Name() string { return "elevators" }
func (s *ElevatorSystem) Order() int   { return 40 }
func (s *ElevatorSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepElevators(dt)
}

// MovementSystem moves actors and resolves door/hazard/actor collisions.
type MovementSystem struct{ session *Session }

func (s *MovementSystem) Name() string { return "movement" }
func (s *MovementSystem) Order() int   { return 50 }
func (s *MovementSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepMovement(dt)
}

// CombatSystem handles human weapons and alien attacks.
type CombatSystem struct{ session *Session }

func (s *CombatSystem) Name() string { return "combat" }
func (s *CombatSystem) Order() int   { return 60 }
func (s *CombatSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepCombat(dt)
}

// TriggerSystem updates level triggers and pickups.
type TriggerSystem struct{ session *Session }

func (s *TriggerSystem) Name() string { return "triggers" }
func (s *TriggerSystem) Order() int   { return 70 }
func (s *TriggerSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepTriggers(dt)
}

// ScriptSystem dispatches events and ticks script components.
type ScriptSystem struct{ session *Session }

func (s *ScriptSystem) Name() string { return "scripts" }
func (s *ScriptSystem) Order() int   { return 80 }
func (s *ScriptSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepScripts(dt)
}

// FinalizeSystem handles world falls and synchronizes ECS actor components.
type FinalizeSystem struct{ session *Session }

func (s *FinalizeSystem) Name() string { return "finalize" }
func (s *FinalizeSystem) Order() int   { return 90 }
func (s *FinalizeSystem) Step(world *ecs.World, dt float32) error {
	_ = world
	return s.session.stepFinalize(dt)
}

// initSystems registers the built-in simulation phases.
func (s *Session) initSystems() {
	s.scheduler = ecs.NewScheduler()
	s.scheduler.Add(&TimersSystem{session: s})
	s.scheduler.Add(&AmbientSystem{session: s})
	s.scheduler.Add(&CommandSystem{session: s})
	s.scheduler.Add(&ElevatorSystem{session: s})
	s.scheduler.Add(&MovementSystem{session: s})
	s.scheduler.Add(&CombatSystem{session: s})
	s.scheduler.Add(&TriggerSystem{session: s})
	s.scheduler.Add(&ScriptSystem{session: s})
	s.scheduler.Add(&FinalizeSystem{session: s})
}

// stepElevators advances kinematic platforms.
func (s *Session) stepElevators(dt float32) error {
	s.updateElevators(dt)
	return nil
}

// stepTimers ticks cooldowns, reload timers, and respawns.
func (s *Session) stepTimers(dt float32) error {
	for _, a := range s.actorList() {
		if a.FireCooldown > 0 {
			a.FireCooldown -= dt
		}
		if a.AttackCooldown > 0 {
			a.AttackCooldown -= dt
		}
		if a.SpawnProtection > 0 {
			a.SpawnProtection -= dt
		}
		if a.HitFlash > 0 {
			a.HitFlash -= dt
		}
		if a.Reloading {
			a.ReloadTimer -= dt
			if a.ReloadTimer <= 0 {
				a.Reloading = false
				a.ReloadTimer = 0
				s.fillMagazine(a)
				s.events = append(s.events, Event{Tick: s.tick, Type: EventReloadDone, Actor: a.ID, Slot: a.Owner})
			}
		}
		if !a.Alive {
			a.RespawnTimer -= dt
			if a.RespawnTimer <= 0 {
				marker := s.chooseSpawnMarker(a.Kind, a.Team, a.Owner, a)
				if a.Kind == KindKeen {
					marker = s.chooseSpawnMarker(KindKeen, a.Team, a.Owner, a)
				}
				pos := marker.Position
				yaw := marker.Yaw
				health := a.MaxHealth
				magazine := a.Weapon.Magazine
				if a.Kind == KindKeen {
					if cp, ok := s.savedCheck[a.ID]; ok {
						pos = cp.Position
						yaw = cp.Yaw
						if cp.SaveState {
							health = cp.Health
							magazine = cp.Magazine
						}
					}
				}
				a.Position = pos
				a.Velocity = maths.Vec3{}
				a.Momentum = maths.Vec3{}
				a.SupportVelocity = maths.Vec3{}
				a.Yaw = yaw
				a.Alive = true
				a.Health = health
				a.Grounded = false
				a.Reloading = false
				a.ReloadTimer = 0
				a.FireCooldown = 0
				a.AttackCooldown = 0
				a.Charge = ChargeNone
				a.ChargeTimer = 0
				a.ChargeHit = false
				a.Focus = 0
				a.path = nil
				a.repathTimer = 0
				a.SpawnProtection = s.spawnProtectionFor(1.5)
				s.clearDoorInsideFor(a.ID)
				if a.Kind != KindKeen {
					a.SpawnProtection = s.spawnProtectionFor(1.0)
				}
				if a.Kind == KindKeen {
					a.Magazine = magazine
				} else {
					a.VoiceCooldown = 2.5 + float32((uint32(a.ID)*37)%45)/10
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventRespawn, Actor: a.ID, Slot: a.Owner,
					Team: a.Team, Point: pos,
				})
			}
		}
	}
	return nil
}

// stepAmbient clears stale focus targets and emits alien vocalizations.
func (s *Session) stepAmbient(dt float32) error {
	for _, a := range s.actorList() {
		if a.Focus == 0 {
			continue
		}
		var target *Actor
		for _, t := range s.actorList() {
			if t.ID == a.Focus {
				target = t
				break
			}
		}
		if target == nil || !target.Alive {
			a.Focus = 0
		}
	}
	for _, a := range s.actorList() {
		if !a.Alive || a.Owner >= 0 || a.Kind == KindKeen {
			continue
		}
		a.VoiceCooldown -= dt
		if a.VoiceCooldown > 0 {
			continue
		}
		a.VoiceCooldown = 5.5 + float32((uint32(a.ID)*17+uint32(s.tick))%50)/10
		target := s.nearestEnemy(a)
		if target == nil || target.Position.Distance(a.Position) > 48 {
			continue
		}
		evType := EventYorpVoice
		if a.Kind == KindGarg {
			evType = EventGargVoice
		}
		s.events = append(s.events, Event{
			Tick: s.tick, Type: evType, Actor: a.ID, Target: target.ID, Team: a.Team,
			Amount: int(a.Kind), Point: a.Position,
		})
	}
	return nil
}

// stepCommands converts human input and bot brains into commands.
func (s *Session) stepCommands(dt float32) error {
	actors := s.actorList()
	n := len(actors)
	if cap(s.tickState.cmds) < n {
		s.tickState.cmds = make([]Command, n)
		s.tickState.firing = make([]bool, n)
		s.tickState.reload = make([]bool, n)
	} else {
		s.tickState.cmds = s.tickState.cmds[:n]
		s.tickState.firing = s.tickState.firing[:n]
		s.tickState.reload = s.tickState.reload[:n]
	}
	for i, a := range actors {
		if !a.Alive {
			s.tickState.cmds[i] = Command{}
			s.tickState.firing[i] = false
			s.tickState.reload[i] = false
			continue
		}
		if a.Owner >= 0 {
			cmd := s.commands[a.Owner]
			s.tickState.cmds[i] = cmd
			s.tickState.firing[i] = cmd.Fire
			s.tickState.reload[i] = cmd.Reload
			a.Yaw = cmd.Yaw
			a.Pitch = cmd.Pitch
		} else {
			s.tickState.cmds[i] = s.botCommand(a, dt)
			a.Yaw = s.tickState.cmds[i].Yaw
		}
	}
	return nil
}

// stepMovement moves actors, resolves doors/hazards/actor separation, and
// updates charge state.
func (s *Session) stepMovement(dt float32) error {
	actors := s.actorList()
	n := len(actors)
	if cap(s.tickState.blockedCharge) < n {
		s.tickState.blockedCharge = make([]bool, n)
		s.tickState.prevPositions = make([]maths.Vec3, n)
	} else {
		s.tickState.blockedCharge = s.tickState.blockedCharge[:n]
		s.tickState.prevPositions = s.tickState.prevPositions[:n]
	}
	for i, a := range actors {
		s.tickState.prevPositions[i] = a.Position
	}
	for i, a := range actors {
		if !a.Alive {
			s.tickState.blockedCharge[i] = false
			continue
		}
		poleActive := s.actorOnPole(a)
		s.tickState.blockedCharge[i] = s.moveActor(a, s.tickState.cmds[i], dt, poleActive)
	}
	s.resolveKeyDoorBlocking(s.tickState.prevPositions)
	s.applyHazardTiles()
	s.resolveActorCollisions()
	for i, a := range actors {
		if a.Alive && a.Kind == KindGarg && a.Charge == ChargeDashing && s.tickState.blockedCharge[i] {
			s.endCharge(a)
		}
	}
	return nil
}

// stepCombat handles human weapons and alien attacks.
func (s *Session) stepCombat(dt float32) error {
	_ = dt
	for i, a := range s.actorList() {
		if !a.Alive || a.Kind != KindKeen || a.Owner < 0 {
			continue
		}
		s.updateHumanWeapon(a, s.tickState.firing[i], s.tickState.reload[i])
	}
	s.resolveAlienAttacks()
	return nil
}

// stepTriggers updates level triggers and pickups.
func (s *Session) stepTriggers(dt float32) error {
	s.updateLevelTriggers(dt)
	s.updatePickups()
	return nil
}

// stepScripts dispatches events and ticks script components.
func (s *Session) stepScripts(dt float32) error {
	if s.scriptSystem == nil {
		return nil
	}
	for _, a := range s.actorList() {
		s.syncActorEntity(a)
	}
	if s.scriptsStarted == false {
		s.scriptsStarted = true
		if err := s.scriptSystem.Dispatch(s.ecs, "level_start", script.Args{
			"level": string(s.LevelID), "mode": string(s.Mode),
		}); err != nil {
			s.events = append(s.events, Event{Tick: s.tick, Type: "script_error", Name: err.Error()})
		}
	}
	pre_script_events := append([]Event(nil), s.events...)
	if err := s.scriptSystem.Step(s.ecs, dt); err != nil {
		s.events = append(s.events, Event{Tick: s.tick, Type: "script_error", Name: err.Error()})
	}
	for _, ev := range pre_script_events {
		_ = s.scriptSystem.Dispatch(s.ecs, string(ev.Type), scriptEventArgs(ev))
	}
	for _, a := range s.actorList() {
		s.applyActorComponents(a)
	}
	return nil
}

// stepFinalize handles world falls and synchronizes ECS actor components.
func (s *Session) stepFinalize(dt float32) error {
	_ = dt
	for _, a := range s.actorList() {
		if a.Alive && a.Position.Y < -60 {
			a.Alive = false
			a.RespawnTimer = 0.5
		}
	}
	for _, a := range s.actorList() {
		s.syncActorEntity(a)
	}
	return nil
}

// spawnProtectionFor returns configured spawn protection or the kind fallback.
func (s *Session) spawnProtectionFor(fallback float32) float32 {
	if s != nil && s.spawnProtection >= 0 {

		return s.spawnProtection
	}
	return fallback
}
