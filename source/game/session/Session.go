package session

import "gokeen/assets"
import "gokeen/engine/camera"
import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import "gokeen/game/components"
import "gokeen/game/modes"
import "gokeen/game/world"
import "gokeen/levels"
import "encoding/json"
import "errors"
import "fmt"
import "math"
import mathrand "math/rand"
import "sort"
import "strings"

// attachLevelWorld connects a built level world and registers already-spawned
// actors as ECS entities.
func (s *Session) attachLevelWorld(built *world.LevelWorld) {

	if built == nil {

		return
	}

	existing_actors := s.actorList()
	s.levelWorld = built
	s.ecs = built.ECS
	s.actorEntities = make(map[ActorID]ecs.EntityID)
	for _, actor := range existing_actors {

		s.attachActorEntity(actor)
	}

	if built.Scripts != nil {

		queue := ecs.NewCommandQueue()
		resolve := func(source_id string) (ecs.EntityID, bool) {

			if built.Builder != nil {
				return built.Builder.ResolveID(source_id)
			} else {
				return 0, false
			}

		}
		s.scriptSystem = &script.System{
			Engine: built.Scripts,
			Queue:  queue,
			OnEmit: func(emitted script.Emitted) {

				s.scriptEmitted = append(s.scriptEmitted, emitted)
				s.recordScriptEmission(emitted)

			},
			NewContext: func(world *ecs.World) script.Context {

				execution := script.NewExecution(world, queue, resolve, func(request camera.Request) {
					s.cameraRequests = append(s.cameraRequests, request)
				}, s.time)
				execution.SetSpawner(func(request script.SpawnRequest) (ecs.EntityID, error) {

					if built.Builder != nil {

						created, err := built.Builder.Spawn(request.Prefab, scene.Placement{
							ID: request.ID, Prefab: request.Prefab,
							Transform: request.Transform, Properties: request.Properties,
						})
						if (err != nil || len(created) == 0) == false {

							_ = world.Set(created[0], components.Spawned{
								Prefab: request.Prefab, Properties: append([]byte(nil), request.RawProperties...),
							})
							return created[0], nil

						} else {
							return 0, err
						}

					} else {
						return 0, nil
					}

				})
				return execution

			},
		}

	}

}

// attachActorEntity registers one actor as an ECS entity if it has no entity
// yet. The actor itself remains the stable component pointer used by existing
// gameplay code.
func (s *Session) attachActorEntity(actor *Actor) ecs.EntityID {

	if actor != nil {

		if s.ecs == nil {

			s.ecs = ecs.NewWorld()
		}

		if s.actorEntities == nil {

			s.actorEntities = make(map[ActorID]ecs.EntityID)
		}

		if existing, ok := s.actorEntities[actor.ID]; ok == false {

			entity_id := s.ecs.Create()
			s.actorEntities[actor.ID] = entity_id
			_ = s.ecs.Set(entity_id, actor)
			transform := components.Transform{}
			transform.Reset(actorTransform(actor))
			_ = s.ecs.Set(entity_id, transform)
			profile := actor.Profile()
			_ = s.ecs.Set(entity_id, components.CharacterBody{
				Kind:           actor.Kind.String(),
				Radius:         profile.Radius,
				Height:         profile.Height,
				EyeHeight:      profile.EyeHeight,
				HeadHeight:     profile.HeadHeight,
				HeadRadius:     profile.HeadRadius,
				MoveSpeed:      profile.MoveSpeed,
				Acceleration:   profile.Acceleration,
				AirControl:     profile.AirControl,
				JumpSpeed:      profile.JumpSpeed,
				Gravity:        profile.Gravity,
				AirDrag:        profile.AirDrag,
				GroundFriction: profile.GroundFriction,
				MaxMomentum:    profile.MaxMomentum,
				Mass:           profile.Mass,
				MaxHealth:      profile.MaxHealth,
				RespawnTime:    profile.RespawnTime,
				Grounded:       actor.Grounded,
				Momentum:       actor.Momentum,
				Support:        actor.SupportVelocity,
			})
			_ = s.ecs.Set(entity_id, components.Health{
				Current:      actor.Health,
				Max:          actor.MaxHealth,
				Invulnerable: actor.SpawnProtection,
			})
			_ = s.ecs.Set(entity_id, components.Identity{
				SourceID: fmt.Sprintf("actor:%d", actor.ID),
				Type:     actor.Kind.String(),
				Name:     actor.Name,
			})
			_ = s.ecs.Set(entity_id, components.Velocity{Linear: actor.Velocity, Angular: actor.Yaw})
			s.attachActorPhysicsBody(entity_id, actor)
			if s.levelWorld != nil && s.levelWorld.Builder != nil {

				s.levelWorld.Builder.BindID(fmt.Sprintf("actor:%d", actor.ID), entity_id)
			}

			return entity_id

		} else {
			return existing
		}

	} else {
		return 0
	}

}

// syncActorEntity updates ECS transform/body/health components after a tick.
func (s *Session) syncActorEntity(actor *Actor) {

	entity_id, ok := s.actorEntities[actor.ID]
	if ok == false {

		return
	}

	if transform, found := s.ecs.Get[components.Transform](entity_id); found == true {

		transform.Set(actorTransform(actor))
	}

	if health, found := s.ecs.Get[components.Health](entity_id); found == true {

		health.Current = actor.Health
		health.Max = actor.MaxHealth
		health.Invulnerable = actor.SpawnProtection

	}

	if body, found := s.ecs.Get[components.CharacterBody](entity_id); found == true {

		profile := actor.Profile()
		body.Kind = actor.Kind.String()
		body.Radius = profile.Radius
		body.Height = profile.Height
		body.EyeHeight = profile.EyeHeight
		body.HeadHeight = profile.HeadHeight
		body.HeadRadius = profile.HeadRadius
		body.MoveSpeed = profile.MoveSpeed
		body.Acceleration = profile.Acceleration
		body.AirControl = profile.AirControl
		body.JumpSpeed = profile.JumpSpeed
		body.Gravity = profile.Gravity
		body.AirDrag = profile.AirDrag
		body.GroundFriction = profile.GroundFriction
		body.MaxMomentum = profile.MaxMomentum
		body.Mass = profile.Mass
		body.MaxHealth = profile.MaxHealth
		body.RespawnTime = profile.RespawnTime
		body.Grounded = actor.Grounded
		body.Momentum = actor.Momentum
		body.Support = actor.SupportVelocity

	}

	if velocity, found := s.ecs.Get[components.Velocity](entity_id); found == true {

		velocity.Linear = actor.Velocity
		velocity.Angular = actor.Yaw

	}

	s.syncActorPhysicsBody(entity_id, actor)

}

// ECS returns the session's entity world.
func (s *Session) ECS() *ecs.World {

	if s == nil {

		return nil
	}

	return s.ecs

}

// LevelWorld returns the built level entity/physics world when available.
func (s *Session) LevelWorld() *world.LevelWorld {

	if s == nil {

		return nil
	}

	return s.levelWorld

}

// ActorEntity returns the entity handle for an actor ID.
func (s *Session) ActorEntity(id ActorID) (ecs.EntityID, bool) {

	if s == nil {

		return 0, false
	}

	entity_id, ok := s.actorEntities[id]
	return entity_id, ok

}

// ActorByEntity returns the actor stored on an ECS entity.
func (s *Session) ActorByEntity(entity_id ecs.EntityID) *Actor {

	if (s == nil || s.ecs == nil) == false {

		actor, ok := s.ecs.Get[*Actor](entity_id)
		if ok == true {
			return *actor
		} else {
			return nil
		}

	} else {
		return nil
	}

}

// TakeCameraRequests returns and clears camera requests emitted by scripts.
func (s *Session) TakeCameraRequests() []camera.Request {

	if (s == nil || len(s.cameraRequests) == 0) == false {

		out := append([]camera.Request(nil), s.cameraRequests...)
		s.cameraRequests = s.cameraRequests[:0]
		return out

	} else {
		return nil
	}

}

// entityForSource resolves a stable level source ID to its ECS entity,
// creating and binding one if an older test constructed a minimal world.
func (s *Session) entityForSource(source_id string) ecs.EntityID {

	if s.levelWorld != nil && s.levelWorld.Builder != nil {
		if existing, ok := s.levelWorld.Builder.ResolveID(source_id); ok == true {
			return existing
		}
	}
	entity_id := s.ecs.Create()
	if s.levelWorld != nil && s.levelWorld.Builder != nil {
		s.levelWorld.Builder.BindID(source_id, entity_id)
	}
	return entity_id

}

// TakeScriptEvents returns and clears events emitted by script actions.
func (s *Session) TakeScriptEvents() []script.Emitted {

	if (s == nil || len(s.scriptEmitted) == 0) == false {

		out := append([]script.Emitted(nil), s.scriptEmitted...)
		s.scriptEmitted = s.scriptEmitted[:0]
		return out

	} else {
		return nil
	}

}

// applyActorComponents copies script-mutated ECS components back onto the
// authoritative actor struct before the next sync.
func (s *Session) applyActorComponents(actor *Actor) {

	entity_id, ok := s.actorEntities[actor.ID]
	if ok == false {

		return
	}

	if health, found := s.ecs.Get[components.Health](entity_id); found == true {

		actor.Health = health.Current
		if health.Max > 0 {

			actor.MaxHealth = health.Max
		}

	}

	if transform, found := s.ecs.Get[components.Transform](entity_id); found == true {

		actor.Position = transform.Value.Position
		forward := transform.Value.Rotation.Rotate(maths.V3(0, 0, -1))
		if forward.X != 0 || forward.Z != 0 {

			actor.Yaw = YawFromDirection(forward)
		}

	}

	if velocity, found := s.ecs.Get[components.Velocity](entity_id); found == true {

		actor.Velocity = velocity.Linear
	}

}

// recordScriptEmission turns well-known script emissions into session state
// and gameplay events.
func (s *Session) recordScriptEmission(emitted script.Emitted) {
	switch emitted.Event {

	case "objective_complete":
		if s.objectives == nil {

			s.objectives = make(map[string]bool)
		}

		objective_id := emitted.Args.String("id", "")
		if objective_id == "" || s.objectives[objective_id] == true {

			return
		}

		s.objectives[objective_id] = true
		s.objectiveOrder = append(s.objectiveOrder, objective_id)
		entity_id := s.DefineObjective(objective_id, "", true)
		if entity_id != 0 {
			if objective, ok := s.ecs.Get[components.Objective](entity_id); ok == true {
				objective.Completed = true
			}
		}
		s.events = append(s.events, Event{
			Tick: s.tick, Type: EventObjectiveComplete, Score: 1,
		})

	case "checkpoint_save":
		checkpoint_id := emitted.Args.String("id", "script_checkpoint")
		point := maths.V3(emitted.Args.Float("x", 0), emitted.Args.Float("y", 0), emitted.Args.Float("z", 0))
		for _, actor := range s.actorList() {

			if actor.Kind != KindKeen {

				continue
			}
			position := point
			if emitted.Args["x"] == nil || emitted.Args["y"] == nil || emitted.Args["z"] == nil {

				position = actor.Position
			}
			s.savedCheck[actor.ID] = checkpointState{
				ID: checkpoint_id, Position: position, Yaw: actor.Yaw,
				Health: actor.Health, Magazine: actor.Magazine, SaveState: true,
			}
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventCheckpoint, Actor: actor.ID, Slot: actor.Owner, Point: position,
			})

		}

	case "level_transition":
		if s.pendingTransit != nil {

			return
		}

		level_id := emitted.Args.String("level", "")
		spawn_id := emitted.Args.String("spawn", "")
		s.pendingTransit = &Transition{
			Level: level_id, Spawn: spawn_id, Done: level_id == "",
		}
		s.events = append(s.events, Event{Tick: s.tick, Type: EventLevelExit})

	default:
		point := maths.V3(emitted.Args.Float("x", 0), emitted.Args.Float("y", 0), emitted.Args.Float("z", 0))
		s.events = append(s.events, Event{
			Tick: s.tick, Type: EventScript, Name: emitted.Event, Point: point,
		})

	}
}

// CompletedObjectives returns completed objective IDs in completion order.
func (s *Session) CompletedObjectives() []string {

	if s == nil {

		return nil
	}

	return append([]string(nil), s.objectiveOrder...)

}

// ObjectiveCompleted reports whether one objective has completed.
func (s *Session) ObjectiveCompleted(id string) bool {

	if s == nil {

		return false
	}

	return s.objectives[id]

}

// actorList returns every actor component in deterministic ECS order.
func (s *Session) actorList() []*Actor {

	if (s == nil || s.ecs == nil) == false {

		stored := s.ecs.Store[*Actor]().Values()
		out := make([]*Actor, 0, len(stored))
		for _, value := range stored {
			if value != nil && *value != nil {

				out = append(out, *value)
			}
		}
		return out

	} else {
		return nil
	}

}

// addSpawnMarkerEntity stores one spawn marker as an ECS entity.
func (s *Session) addSpawnMarkerEntity(marker SpawnMarker) ecs.EntityID {

	if s.ecs == nil {

		s.ecs = ecs.NewWorld()
	}

	entity_id := s.ecs.Create()
	transform := components.Transform{}
	transform.Reset(maths.Transform{
		Position: marker.Position,
		Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), -marker.Yaw),
		Scale:    maths.V3(1, 1, 1),
	})
	_ = s.ecs.Set(entity_id, transform)
	_ = s.ecs.Set(entity_id, components.SpawnPoint{
		Kind: spawnKindForActor(marker.Kind), Slot: marker.Slot, Yaw: marker.Yaw,
	})
	return entity_id

}

// spawnMarkersFor returns all ECS spawn markers compatible with kind.
func (s *Session) spawnMarkersFor(kind ActorKind) []SpawnMarker {

	if (s == nil || s.ecs == nil) == false {

		var out []SpawnMarker
		var fallback []SpawnMarker
		s.ecs.Store[components.SpawnPoint]().Each(func(entity_id ecs.EntityID, point *components.SpawnPoint) {

			exact := spawnPointMatches(point.Kind, kind)
			vorticon_fallback := kind.IsVorticon() && isVorticonSpawnPoint(point.Kind)
			if exact == false && vorticon_fallback == false {
				return
			}
			position := maths.Vec3{}
			if transform, ok := s.ecs.Get[components.Transform](entity_id); ok == true {
				position = transform.Value.Position
			}
			marker := SpawnMarker{Kind: kind, Position: position, Yaw: point.Yaw, Slot: point.Slot}
			if exact == true {
				out = append(out, marker)
			} else {
				fallback = append(fallback, marker)
			}

		})
		if len(out) == 0 {
			return fallback
		} else {
			return out
		}

	} else {
		return nil
	}

}

// navGridFor returns the derived navigation grid resource for kind.
func (s *Session) navGridFor(kind ActorKind) *navGrid {

	if (s == nil || s.ecs == nil) == false {

		grids, ok := s.ecs.Resource[sessionNavGrids]()
		if (ok == false || grids == nil) == false {
			return (*grids)[kind]
		} else {
			return nil
		}

	} else {
		return nil
	}

}

// ApplyActorState copies saved actor snapshots onto matching runtime actors and
// refreshes their ECS components. Used when rebuilding a live playtest scene.
func (s *Session) ApplyActorState(actors []Actor) {

	if s == nil {

		return
	}

	for _, snapshot := range actors {

		actor := s.Actor(snapshot.ID)
		if actor == nil {

			continue
		}

		*actor = snapshot
		if _, ok := s.ActorEntity(actor.ID); ok == true {
			s.syncActorEntity(actor)
		}

	}

}

// ApplyPlayerLoadout sets a human slot's carry-over loadout and refreshes ECS.
func (s *Session) ApplyPlayerLoadout(slot, health, ammo int, is_pogo bool, keys uint8) {

	if s == nil {

		return
	}

	actor := s.ActorByOwner(slot)
	if actor == nil {

		return
	}

	if health > 0 {

		if health > actor.MaxHealth {

			health = actor.MaxHealth
		}
		actor.Health = health

	}
	if ammo > 0 && s.Rules.AmmoMode != "disabled" {

		actor.Ammo = ammo
	}
	actor.PogoEnabled = is_pogo && s.Rules.PogoAllowed
	actor.Keys = keys
	if _, ok := s.ActorEntity(actor.ID); ok == true {
		s.syncActorEntity(actor)
	}

}

// SetTeamScore sets the authoritative score for a team.
func (s *Session) SetTeamScore(team Team, score int) {

	if s == nil || int(team) >= len(s.score) || score < 0 {

		return
	}

	s.score[team] = score

}

func (s *Session) nearestEnemy(a *Actor) *Actor {

	var best *Actor
	best_dist := float32(math.Inf(1))
	for _, t := range s.actorList() {

		if t.Alive == false || t.Team.Enemy(a.Team) == false {
			continue
		}
		d := t.Position.Sub(a.Position)
		dist := d.X*d.X + d.Z*d.Z + d.Y*d.Y*0.5
		if dist < best_dist {

			best_dist = dist
			best = t

		}

	}
	return best

}

func (s *Session) botCommand(a *Actor, dt float32) Command {

	if a.Kind == KindVorticonElder {

		if a.Focus == 0 && a.ElderAimTimer <= 0 && a.ElderReleaseTimer <= 0 {
			a.notice(s.visibleTarget(a))
		}
		return s.elderCommand(a, dt)

	}
	if a.Kind != KindRobot {

		target := s.visibleTarget(a)
		a.notice(target)
		if target == nil {

			a.Focus = 0
			// Martians keep navigating around cover, even before they see Keen.
			if (a.Kind == KindYorp || a.Kind == KindGarg) && a.Charge == ChargeNone {
				if goal := s.nearestEnemy(a); goal != nil {
					return botMoveCommand(YawFromDirection(goal.Position.Sub(a.Position)), s.botNavDirection(a, goal, dt))
				}
			}
			if a.Kind.IsVorticon() == true {
				return Command{Yaw: a.Yaw + .48*dt}
			} else {
				// Still wind down a charge if the last target died.
				return s.idleBotCommand(a, dt)
			}

		}
		a.Focus = target.ID + 1
		to_target := target.Position.Sub(a.Position)
		dx, dz := to_target.X, to_target.Z
		dist_horiz := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		dy := target.Position.Y - a.Position.Y
		target_yaw := float32(math.Atan2(float64(dx), float64(-dz)))

		if a.AlertTimer > 0 && a.Charge == ChargeNone {

			if a.Kind == KindVorticonGrunt {
				a.AttackCooldown = max(a.AttackCooldown, VorticonAimDelay)
			}
			return Command{Yaw: target_yaw}

		}
		switch a.Kind {

		case KindGarg:
			return s.gargCommand(a, target, target_yaw, dist_horiz, dy, dt)

		case KindYorp:
			if (dist_horiz <= YorpAttackRange*0.82 && absf(dy) < 1.4) == false {

				desired := s.botNavDirection(a, target, dt)
				cmd := botMoveCommand(target_yaw, desired)
				if a.Grounded && a.leapCooldown <= 0 && dist_horiz > 2.4 && dist_horiz < 4.2 &&
					absf(dy) < 1 && s.hasClearShot(a.Eye(), target.Center(), dist_horiz) {

					cmd.Jump = true
					a.leapCooldown = 1.6

				}
				return cmd

			} else {
				return Command{Yaw: target_yaw}
			}

		case KindVorticonGuard, KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman:
			return s.vorticonCommand(a, target, target_yaw, dist_horiz, dy, dt)

		default:
			return Command{Yaw: a.Yaw}

		}

	} else {
		return s.robotCommand(a, dt)
	}

}

func (s *Session) idleBotCommand(a *Actor, dt float32) Command {

	if (a.Kind != KindGarg || a.Charge == ChargeNone) == false {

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

	} else {
		return Command{Yaw: a.Yaw}
	}

}

func (s *Session) gargCommand(a *Actor, target *Actor, target_yaw, dist_horiz, dy, dt float32) Command {

	switch a.Charge {

	case ChargeWindup:
		a.ChargeTimer -= dt
		if target == nil || target.Alive == false {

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
	if a.AttackCooldown <= 0 && dist_horiz >= GargChargeMin && dist_horiz <= GargChargeRange && absf(dy) <= 1.6 {

		dir := maths.V3(dxOf(target.Position.Sub(a.Position)), 0, dzOf(target.Position.Sub(a.Position)))
		if dir.LengthSquared() > 1e-6 {

			dir = dir.Normalize()
			if s.hasClearShot(a.Eye(), target.Center(), dist_horiz) == true {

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
	if (dist_horiz <= GargBiteRange*0.82 && absf(dy) < 1.6) == false {

		desired := s.botNavDirection(a, target, dt)
		return botMoveCommand(target_yaw, desired)

	} else {
		return Command{Yaw: target_yaw}
	}

}

func (s *Session) hasClearShot(from, to maths.Vec3, _ float32) bool {

	if s.World != nil {

		delta := to.Sub(from)
		dist := delta.Length()
		if dist >= 0.05 {

			dir := delta.Scale(1 / dist)
			_, blocked := s.World.Raycast(maths.NewRay(from, dir), dist-0.2)
			return !blocked

		} else {
			return true
		}

	} else {
		return true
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
	if (nav == nil || len(nav.nodes) == 0) == false {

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
		target_moved := target.Position.Sub(a.pathTarget)
		target_moved.Y = 0
		if target.ID != a.lastTarget || target_moved.Length() > 1.5 {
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
		if len(a.path) != 0 {

			for a.pathNode < len(a.path) {

				p := nav.nodes[a.path[a.pathNode]].pos
				dx, dz := p.X-a.Position.X, p.Z-a.Position.Z
				if dx*dx+dz*dz < 0.42*0.42 && absf(p.Y-a.Position.Y) < 1.0 {

					a.pathNode++
					continue

				}
				break

			}
			if a.pathNode < len(a.path) {

				p := nav.nodes[a.path[a.pathNode]].pos
				d := maths.V3(p.X-a.Position.X, 0, p.Z-a.Position.Z)
				if d.LengthSquared() >= 1e-6 {
					return d.Normalize()
				} else {
					return direct
				}

			} else {
				return direct
			}

		} else {
			return direct
		}

	} else {
		return direct
	}

}

func (s *Session) resolveAlienAttacks() {
	for _, a := range s.actorList() {

		if a.Alive == false || a.Effect.Kind == EffectFrozen || a.Owner >= 0 || a.Kind == KindKeen || a.Kind == KindVorticonElder {
			continue
		}
		p := profiles[a.Kind]
		if a.Kind == KindGarg && a.Charge == ChargeDashing {

			if a.ChargeHit == false {
				for _, t := range s.actorList() {

					if t.Alive == false || t.Team.Enemy(a.Team) == false || verticalOverlap(a, t) == false {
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
		if a.Kind == KindRobot {

			s.robotAttack(a)
			continue

		}
		if a.Kind == KindGarg && a.Charge != ChargeNone {
			continue
		}
		if a.AttackCooldown > 0 || a.Focus == 0 || a.AlertTimer > 0 {
			continue
		}
		target := s.Actor(a.Focus - 1)
		if a.CanSee(target, s.World) == false || (verticalOverlap(a, target) == false && a.Kind != KindVorticonGrunt && a.Kind != KindVorticonWoman) {
			continue
		}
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

		case KindVorticonGuard, KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman:
			s.vorticonAttack(a, target, dist)

		}

	}
}

func (s *Session) updateHumanWeapon(a *Actor, cmd Command) {

	is_fire, is_reload := cmd.Fire && a.SpecialActive == false && a.Dodge.Remaining <= 0, cmd.Reload

	if a.Weapon.Magazine <= 0 {
		return
	}
	can_reload := a.Ammo != 0 && a.Magazine < a.Weapon.Magazine
	if is_reload && a.Reloading == false && can_reload {
		s.startReload(a)
	}
	if is_fire && a.Reloading == false && a.FireCooldown <= 0 {

		if a.Magazine <= 0 {

			if can_reload == true {
				s.startReload(a)
			} else if a.FireCooldown <= 0 {

				a.FireCooldown = 0.25
				s.events = append(s.events, Event{Tick: s.tick, Type: EventEmpty, Actor: a.ID, Slot: a.Owner})

			}
			return

		}
		a.Magazine--
		a.FireCooldown = a.Weapon.FireInterval
		s.fireHitscan(a, cmd)
		if a.Magazine == 0 && a.Ammo != 0 && a.Reloading == false {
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

func (s *Session) fireHitscan(a *Actor, cmd Command) {

	origin := a.Eye()
	dir := AimDirection(a.Yaw, a.Pitch)
	if cmd.HasAimRay == true && cmd.AimDirection.LengthSquared() > 1e-8 {

		aim_point := aimConvergencePoint(s, a, cmd.AimOrigin, cmd.AimDirection, a.Weapon.Range)
		to_point := aim_point.Sub(origin)
		if to_point.LengthSquared() > 1e-8 {

			dir = to_point.Normalize()

		}

	}
	s.traceHitscan(a, dir, a.Weapon)

}

// Player and enemy shots use the same path through evading actors and portals.
func (s *Session) traceHitscan(a *Actor, dir maths.Vec3, weapon WeaponSpec) {

	const max_portal_jumps = 4
	origin := a.Eye()
	remaining := weapon.Range
	var segments []shotSegment
	var final_target *Actor
	final_point := origin
	final_dir := dir
	final_headshot := false

	for jumps := 0; ; jumps++ {

		nearest := remaining
		hit_world := false
		var normal maths.Vec3
		if s.World != nil {
			if hit, ok := s.World.Raycast(maths.NewRay(origin, dir), nearest); ok == true {

				nearest = hit.Distance
				hit_world = true
				normal = hit.Normal

			}
		}
		var target *Actor
		headshot := false
		for _, t := range s.actorList() {

			if t.Alive == false || t == a {
				continue
			}
			// Neutral Elders are shootable by Keen weapons even without friendly
			// fire. Applying the hit starts retaliation; other actors ignore him.
			elder_target := t.Kind == KindVorticonElder && a.Kind == KindKeen
			if elder_target == false && t.Team.Enemy(a.Team) == false && s.friendlyFire == false {
				continue
			}
			dist, head, ok := rayActor(origin, dir, t, nearest)
			if ok == false || dist >= nearest {
				continue
			}
			nearest = dist
			target = t
			headshot = head
			hit_world = false
			normal = dir.Scale(-1)

		}

		// A shot crosses a portal only when its aperture is the nearest thing
		// along the ray. This mirrors the player's aperture-plane crossing and
		// rotates both the ray direction and its entry offset through the pair.
		var portal_door *components.Door
		portal_t := float32(0)
		if jumps < max_portal_jumps {
			s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {

				if d.Kind != components.DoorTransport || d.DestPos == nil {
					return
				}
				t, ok := rayPortalAperture(origin, dir, d)
				if ok == false || t > remaining || t >= nearest {
					return
				}
				if portal_door == nil || t < portal_t {

					portal_door = d
					portal_t = t

				}

			})
		}

		if portal_door != nil {

			d := portal_door
			entry := origin.Add(dir.Scale(portal_t))
			segments = append(segments, shotSegment{origin: origin, dir: dir, point: entry})
			remaining -= portal_t
			if remaining <= 0.01 {

				final_target, final_point, final_dir, final_headshot = nil, entry, dir, false
				break

			}
			exit_center := d.DestPos.Add(maths.V3(0, d.Volume.Y*0.5, 0))
			exit_point := exit_center.Add(TransformPortalDirection(entry.Sub(d.Position), d.Yaw, d.DestYaw))
			new_dir := TransformPortalDirection(dir, d.Yaw, d.DestYaw)
			if new_dir.LengthSquared() < 1e-8 {

				final_target, final_point, final_dir, final_headshot = nil, entry, dir, false
				break

			}
			dir = new_dir.Normalize()
			origin = exit_point.Add(dir.Scale(0.02))
			remaining -= 0.02
			continue

		}

		point := origin.Add(dir.Scale(nearest))
		seg := shotSegment{
			origin: origin, dir: dir, point: point, normal: normal,
			headshot: headshot, hitWorld: hit_world,
		}
		if target != nil {
			seg.target = target.ID
		} else if hit_world == true {
			seg.normal = normal
		}
		segments = append(segments, seg)
		final_target, final_point, final_dir, final_headshot = target, point, dir, headshot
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
	if final_target == nil {
		return
	}
	damage := float32(weapon.Damage)
	if final_headshot == true {
		damage *= weapon.HeadMultiplier
	}
	s.applyDamage(final_target, a, int(math.Round(float64(damage))), final_headshot, final_point, final_dir)

}

// applyDamage deals damage, emits hit/kill events, updates the team score, and
// schedules a respawn. Friendly fire is ignored by callers and re-checked here.
func (s *Session) applyDamage(target, attacker *Actor, damage int, is_headshot bool, point, direction maths.Vec3) int {

	if target == nil || target.Alive == false || damage <= 0 || attacker == nil {
		return 0
	} else if target == attacker {
		return 0
	}
	if target.Kind == KindVorticonElder {
		// Only direct Keen weapon hits consume a literal Elder hit. Collateral
		// projectiles, environment effects, and non-Keen sources are ignored.
		if attacker.Kind != KindKeen {
			return 0
		}
	} else if attacker.Kind == KindVorticonElder {
		// Retaliation is allowed outside teams, but only against a Keen that
		// currently owes this specific Elder a landed hit.
		if target.Kind != KindKeen || attacker.elderDebt(target.ID) <= 0 {
			return 0
		}
	} else if target.Team.Enemy(attacker.Team) == false && s.friendlyFire == false {
		return 0
	}
	if target.SpawnProtection <= 0 && (target.Evading()) == false {
		{

			actual := damage
			if target.Kind == KindVorticonElder {

				actual = target.ApplyElderDamage(attacker.ID)
				target.notice(attacker)

			} else {

				if actual > target.Health {
					actual = target.Health
				}
				target.Health -= actual

			}
			if actual > 0 {

				target.HitFlash = 0.16
				target.LastAttacker = attacker.ID
				if target.Health > 0 && target.Kind != KindVorticonElder {
					if target.Kind.IsVorticon() == true {
						target.Yaw = YawFromDirection(attacker.Position.Sub(target.Position))
					} else {
						s.robotReactToHit(target, attacker, direction)
					}
				}
				if point.LengthSquared() == 0 {
					point = target.Center()
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventHit, Actor: attacker.ID, Target: target.ID,
					Slot: attacker.Owner, Team: attacker.Team, Amount: actual, Headshot: is_headshot,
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
					if target.Kind == KindVorticonElder {

						target.clearElderDebts()
						s.cancelElderConjures(target.ID)

					}
					s.score[attacker.Team]++
					s.events = append(s.events, Event{
						Tick: s.tick, Type: EventKill, Actor: attacker.ID, Target: target.ID,
						Slot: attacker.Owner, Team: attacker.Team, Amount: actual, Headshot: is_headshot,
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

			} else {
				return 0
			}

		}
	} else {
		return 0
	}

}

func (s *Session) configureKeenMechanics(level *levels.Level) error {

	door_entities := map[string]ecs.EntityID{}
	elevator_entities := map[string]ecs.EntityID{}
	type pendingSwitch struct {
		entity_id ecs.EntityID
		link      string
	}
	var pending []pendingSwitch

	for _, e := range level.Entities {
		switch e.Type {

		case "key_door":
			props, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
			if err == nil {

				key := KeyMask(props.Key)
				card_id, card_ok := levels.KeyCardID(props.Key)
				if key != 0 && card_ok == true {

					size, radius := props.ResolveVolume(levels.Vec3{2, 4, 2})
					entity_id := s.entityForSource(e.ID)
					key_door := components.KeyDoor{
						ID:       e.ID,
						Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
						Yaw:      e.Transform.Rotation[1] * maths.DegToRad,
						Size:     size.Vector(),
						Radius:   radius,
						Key:      key,
						Card:     card_id,
					}
					if old, found := s.ecs.Get[components.KeyDoor](entity_id); found == true {
						key_door.Open = old.Open
					}
					if err := s.ecs.Set(entity_id, key_door); err == nil {
						door_entities[e.ID] = entity_id
					} else {
						return err
					}

				} else {
					return fmt.Errorf("session.Session.ConfigureKeenMechanics: Key door %q has invalid key %q", e.ID, props.Key)
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureKeenMechanics: Key door %q: %w", e.ID, err)
			}

		case "elevator":
			props, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{2, 1, 2})
				speed := props.Speed
				if speed <= 0 {
					speed = 3
				}
				wait := props.Wait
				if wait < 0 {
					wait = 0
				}
				start_pos := e.Transform.Position.Vector().Add(props.OffsetVector().Vector())
				points := []components.ElevatorWaypoint{{Position: start_pos, Wait: wait}}
				if len(props.Path) > 0 {
					for _, wp := range props.Path {
						points = append(points, components.ElevatorWaypoint{Position: wp.Position.Vector(), Wait: wp.Wait})
					}
				} else {
					points = append(points, components.ElevatorWaypoint{Position: props.TargetPosition.Vector(), Wait: wait})
				}
				activation := props.Activation
				if activation == "" {
					activation = levels.ElevatorActivationRider
				}
				mode := props.Mode
				if mode == "" {
					mode = levels.ElevatorModePingPong
				}
				elev := components.Elevator{
					ID: e.ID, Position: start_pos, Points: points,
					Index: 0, Dir: 1,
					Size: size.Vector(), Radius: radius, Speed: speed, Wait: wait,
					Activation: activation, Mode: mode,
					Riders: make(map[uint32]bool),
				}
				if activation == levels.ElevatorActivationAuto {
					elev.StartTrip()
				}
				entity_id := s.entityForSource(e.ID)
				if old, found := s.ecs.Get[components.Elevator](entity_id); found == true && elevatorRouteEqual(*old, elev) == true {

					elev.Position = old.Position
					elev.Index = old.Index
					elev.Dir = old.Dir
					elev.State = old.State
					elev.WaitTimer = old.WaitTimer
					elev.Velocity = old.Velocity
					elev.Active = old.Active
					elev.Riders = old.Riders

				}
				if err := s.ecs.Set(entity_id, elev); err == nil {

					stored_elevator, _ := s.ecs.Get[components.Elevator](entity_id)
					if stored_elevator != nil {
						s.attachElevatorPhysicsBody(entity_id, stored_elevator)
					}
					elevator_entities[e.ID] = entity_id

				} else {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureKeenMechanics: Elevator %q: %w", e.ID, err)
			}

		case "pickup":
			props, err := levels.DecodeEntityProps[levels.PickupProps](e)
			if err == nil {

				entity_id := s.entityForSource(e.ID)
				pickup := components.Pickup{
					ID:       e.ID,
					Item:     props.Item,
					Amount:   props.Amount,
					Score:    props.Score,
					Position: e.Transform.Position.Vector(),
					Radius:   .5,
				}
				if old, found := s.ecs.Get[components.Pickup](entity_id); found == true {
					pickup.Collected = old.Collected
				}
				if err := s.ecs.Set(entity_id, pickup); err != nil {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureKeenMechanics: Pickup %q: %w", e.ID, err)
			}

		case "switch":
			props, err := levels.DecodeEntityProps[levels.SwitchProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{1, 2, 1})
				entity_id := s.entityForSource(e.ID)
				sw := components.Switch{
					ID:       e.ID,
					Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Volume:   size.Vector(),
					Radius:   radius,
					Cooldown: props.Cooldown,
					Once:     props.Once,
					Inside:   make(map[uint32]bool),
				}
				if old, found := s.ecs.Get[components.Switch](entity_id); found == true {

					sw.Once = old.Once
					sw.Activated = old.Activated
					sw.CooldownTimer = old.CooldownTimer
					sw.Inside = old.Inside

				}
				if err := s.ecs.Set(entity_id, sw); err == nil {
					pending = append(pending, pendingSwitch{entity_id: entity_id, link: props.Link})
				} else {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureKeenMechanics: Switch %q: %w", e.ID, err)
			}

		}
	}
	for _, ps := range pending {

		sw, ok := s.ecs.Get[components.Switch](ps.entity_id)
		if ok == false {
			continue
		}
		if idx, found := door_entities[ps.link]; found == true {
			sw.LinkDoor = idx
		} else if idx, found := elevator_entities[ps.link]; found == true {
			sw.LinkElevator = idx
		} else {
			return fmt.Errorf("session.Session.ConfigureKeenMechanics: Switch %q links to missing key door or elevator %q", sw.ID, ps.link)
		}

	}
	return nil

}

func (s *Session) Elevators() []ElevatorView {

	out := make([]ElevatorView, 0)
	for _, e := range s.ecs.Store[components.Elevator]().Values() {
		out = append(out, ElevatorView{
			ID: e.ID, Point: e.Position, Size: e.Size, Velocity: e.Velocity, State: uint8(e.State),
		})
	}
	return out

}

func (s *Session) updateElevators(dt float32) {
	s.ecs.Store[components.Elevator]().Each(func(entity_id ecs.EntityID, e *components.Elevator) {

		old := e.Position
		if e.State == components.ElevatorWaiting {

			e.WaitTimer -= dt
			if e.WaitTimer <= 0 {

				e.WaitTimer = 0
				e.ContinueRoute()

			}

		}
		if e.State == components.ElevatorMoving {

			goal := e.Points[e.Index].Position
			delta := goal.Sub(e.Position)
			dist := delta.Length()
			step := e.Speed * dt
			if dist <= step || dist < 1e-5 {
				e.Position = goal
			} else {
				e.Position = e.Position.Add(delta.Scale(step / dist))
			}

		}
		move := e.Position.Sub(old)
		if move.LengthSquared() > 0 {

			blocked := false
			type movedRider struct {
				actor *Actor
				pos   maths.Vec3
			}
			moved := make([]movedRider, 0, len(e.Riders))
			for _, a := range s.actorList() {

				if a.Alive == false || a.Effect.Kind == EffectFrozen || e.Riders[uint32(a.ID)] == false {
					continue
				}
				old_pos := a.Position
				want := old_pos.Add(move)
				if s.World != nil {

					p := a.Profile()
					capsule := profileCapsule(p, want)
					pushed, hit := s.World.ResolveCapsule(capsule)
					if hit && pushed.A.Distance(capsule.A) > 0.03 {

						blocked = true
						break

					}

				}
				moved = append(moved, movedRider{actor: a, pos: want})

			}
			if blocked == true {

				e.Position = old
				e.Velocity = maths.Vec3{}

			} else {

				for _, m := range moved {
					m.actor.Position = m.pos
				}
				if dt > 0 {
					e.Velocity = move.Scale(1 / dt)
				}

			}

		} else {
			e.Velocity = maths.Vec3{}
		}
		if e.State == components.ElevatorMoving && e.Position.Distance(e.Points[e.Index].Position) < 1e-4 {
			e.OnArrival()
		}
		s.syncElevatorPhysicsBody(entity_id, e)

	})
}

func (s *Session) applyElevatorSupport(a *Actor, prev_y float32) {

	old_support := a.SupportVelocity
	a.SupportVelocity = maths.Vec3{}
	supported := false
	vertical_vel := a.Velocity.Y + a.Momentum.Y
	for _, e := range s.ecs.Store[components.Elevator]().Values() {

		top := e.Position.Y + e.Size.Y*0.5
		if elevatorFootprintContains(a.Position, e.Position, e.Size, 0.25) == false {
			continue
		}
		if a.Position.Y <= top+0.16 && a.Position.Y >= top-0.5 &&
			prev_y >= top-0.35 && vertical_vel <= 0.5 {

			a.Position.Y = top
			a.Velocity.Y = 0
			a.Momentum.Y = 0
			a.Grounded = true
			a.SupportVelocity = e.Velocity
			supported = true
			if e.Riders[uint32(a.ID)] == false {

				e.Riders[uint32(a.ID)] = true
				if e.Activation == levels.ElevatorActivationRider {
					e.StartTrip()
				}

			}
			break

		}

	}
	if supported == true {
		return
	}
	for _, e := range s.ecs.Store[components.Elevator]().Values() {
		if e.Riders[uint32(a.ID)] == true {
			delete(e.Riders, uint32(a.ID))
		}
	}
	if old_support.LengthSquared() > 0 {

		a.Momentum = a.Momentum.Add(old_support)
		a.momentumClamp()

	}

}

// resolveElevatorBoxes keeps actors solid against moving platforms from the
// side and below. Top-surface support is handled by applyElevatorSupport.
func (s *Session) actorOnPole(a *Actor) bool {

	if s.ecs.Store[components.PoleVolume]().Len() != 0 {

		hits := s.triggerCapsuleEntities(a)
		has_physics := s.hasPhysicsTriggers()
		on_pole := false
		s.ecs.Store[components.PoleVolume]().Each(func(entity_id ecs.EntityID, p *components.PoleVolume) {

			if on_pole == true {
				return
			}
			if has_physics == true {

				if hits[entity_id] == true {
					on_pole = true
				}
				return

			}
			if actorOverlapsTileVolume(a, p.Min, p.Max) == true {
				on_pole = true
			}

		})
		return on_pole

	} else {
		return false
	}

}

func (s *Session) resolveKeyDoorBlocking(prev_positions []maths.Vec3) {
	for idx, a := range s.actorList() {

		if a.Alive == false || a.Effect.Kind == EffectFrozen || a.Kind != KindKeen {
			continue
		}
		hits := s.triggerCapsuleEntities(a)
		has_physics := s.hasPhysicsTriggers()
		s.ecs.Store[components.KeyDoor]().Each(func(entity_id ecs.EntityID, d *components.KeyDoor) {

			if d.Open == true {
				return
			}
			if has_physics == true {
				if hits[entity_id] == false {

					return
				}
			} else if actorOverlapsVolume(a, d.Position, d.Size, d.Radius) == false {
				return
			}
			if a.Keys&d.Key != 0 && (s.Rules.Encounter == nil || d.ID != s.Rules.Encounter.Gate) {

				a.Keys &^= d.Key
				d.Open = true
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventDoorOpen, Name: d.ID, Actor: a.ID, Slot: a.Owner,
					Team: a.Team, Point: d.Position,
				})

			} else if idx < len(prev_positions) {

				a.Position = prev_positions[idx]
				a.Velocity.X = 0
				a.Velocity.Z = 0

			}

		})

	}
}

func (s *Session) applyHazardTiles() {

	if s.ecs.Store[components.HazardVolume]().Len() == 0 {
		return
	}
	for _, a := range s.actorList() {

		if a.Alive == false || a.SpawnProtection > 0 {
			continue
		}
		hits := s.triggerCapsuleEntities(a)
		has_physics := s.hasPhysicsTriggers()
		var hit_hazard *components.HazardVolume
		s.ecs.Store[components.HazardVolume]().Each(func(entity_id ecs.EntityID, h *components.HazardVolume) {

			if hit_hazard != nil && hit_hazard.Kind != levels.TileWater {
				return
			}
			if h.Kind == levels.TileWater && (a.thawImmunity > 0 || a.Effect.Kind == EffectFrozen) {
				return
			}
			if h.Kind == levels.TileHazard && a.Kind == KindVorticonElder {
				return
			}
			if has_physics == true {

				if hits[entity_id] == true {
					hit_hazard = h
				}
				return

			}
			center := h.Min.Add(h.Max).Scale(0.5)
			size := h.Max.Sub(h.Min)
			if actorOverlapsVolume(a, center, size, 0) == true {
				hit_hazard = h
			}

		})
		if hit_hazard != nil {
			s.contactHazard(a, hit_hazard)
		}

	}

}

func (s *Session) updatePickups() {

	if s.ecs.Store[components.Pickup]().Len() == 0 {
		return
	}
	// All pickups see the same post-movement capsule. Query once per player
	// rather than scanning the entire hazard field for every collectible.
	actors := s.actorList()
	hits := make(map[ActorID]map[ecs.EntityID]bool)
	if s.hasPhysicsTriggers() == true {
		for _, a := range actors {
			if a.Alive && a.Kind == KindKeen && a.Effect.Kind != EffectFrozen {
				hits[a.ID] = s.triggerCapsuleEntities(a)
			}
		}
	}
	s.ecs.Store[components.Pickup]().Each(func(entity_id ecs.EntityID, p *components.Pickup) {

		if p.Collected == true {
			return
		}
		for _, a := range actors {

			if a.Alive == false || a.Effect.Kind == EffectFrozen || a.Kind != KindKeen {
				continue
			}
			if s.hasPhysicsTriggers() == true {

				if hits[a.ID][entity_id] == false {
					continue
				}

			} else {

				if actorOverlapsVolume(a, p.Position.Add(maths.V3(0, .5, 0)), maths.V3(1, 1, 1), 0) == false {
					continue
				}

			}
			if s.applyPickup(a, p) == false {
				continue
			}
			p.Collected = true
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventPickup, Name: p.ID, Actor: a.ID, Slot: a.Owner,
				Team: a.Team, Point: p.Position,
			})
			break

		}

	})

}

func (s *Session) applyPickup(a *Actor, p *components.Pickup) bool {

	item := strings.ToLower(strings.TrimSpace(p.Item))

	score := p.Score
	default_score := func(v int) int {

		if score != 0 {
			return score
		} else {
			return v
		}

	}
	if s.Rules.AmmoMode == "disabled" && (item == "battery" || item == "gun" || item == "soda") {
		return false
	} else if card, ok := levels.KeyCardByID(keyCardPickupAlias(item)); ok == true {

		a.Keys |= KeyMask(card.ID)
		score = default_score(100)

	} else {
		switch item {

		case "pogo", "pogostick":
			if s.Rules.PogoAllowed == true {

				a.PogoEnabled = true
				score = default_score(100)

			} else {
				return false
			}

		case "gun":
			a.HasGun = true
			amount := p.Amount
			if amount <= 0 {
				amount = 20
			}
			if a.Ammo >= 0 {
				a.Ammo += amount
			} else {
				a.Magazine = a.Weapon.Magazine
			}
			score = default_score(100)

		case "pizza":
			amount := p.Amount
			if amount <= 0 {
				amount = 25
			}
			a.Health += amount
			if a.Health > a.MaxHealth {
				a.Health = a.MaxHealth
			}

		case "battery":
			if a.Ammo >= 0 {
				a.Ammo += 10
			}

		case "soda":
			amount := p.Amount
			if amount <= 0 {
				amount = 10
			}
			if a.Ammo >= 0 {
				a.Ammo += amount
			}

		case "lollipop", "book", "bear", "teddy", "chocolate", "burger", "cake", "key":
			score = default_score(50)

		default:
			if score <= 0 {
				return false
			}

		}
	}
	a.PickupScore += score
	return true

}

func (s *Session) activateSwitch(sw *components.Switch, actor *Actor) {

	if sw.LinkDoor != 0 {
		if d, ok := s.ecs.Get[components.KeyDoor](sw.LinkDoor); ok == true {
			if d.Open == false {

				d.Open = true
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventDoorOpen, Name: d.ID, Actor: actor.ID, Slot: actor.Owner,
					Team: actor.Team, Point: d.Position,
				})

			}
		}
	}
	if sw.LinkElevator != 0 {
		if e, ok := s.ecs.Get[components.Elevator](sw.LinkElevator); ok == true {
			e.StartTrip()
		}
	}

}

// configureLevelEntities attaches checkpoint and door components to the
// entities created by game/world, then optionally relocates the first human
// slot to an entry spawn entity.
func (s *Session) configureLevelEntities(level *levels.Level, entry_spawn string) error {

	door_entities := make(map[string]ecs.EntityID)
	for _, e := range level.Entities {
		switch e.Type {

		case "checkpoint":
			props, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
				entity_id := s.entityForSource(e.ID)
				if err := s.ecs.Set(entity_id, components.Checkpoint{
					ID:       e.ID,
					Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Volume:   size.Vector(), Radius: radius, SaveState: props.SavesState(),
				}); err != nil {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureLevelEntities: Checkpoint %q: %w", e.ID, err)
			}

		case "exit", "level_exit":
			props, err := levels.DecodeEntityProps[levels.ExitProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
				entity_id := s.entityForSource(e.ID)
				door := components.Door{
					ID: e.ID, Kind: components.DoorLevelExit,
					Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
					TargetLevel: props.TargetLevel, Cooldown: 0.5,
				}
				s.copyDoorRuntimeState(entity_id, &door)
				if err := s.ecs.Set(entity_id, door); err == nil {
					door_entities[e.ID] = entity_id
				} else {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureLevelEntities: Exit %q: %w", e.ID, err)
			}

		case "sublevel_door":
			props, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
				entity_id := s.entityForSource(e.ID)
				door := components.Door{
					ID: e.ID, Kind: components.DoorSublevel,
					Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
					TargetLevel: props.TargetLevel, TargetSpawn: props.TargetSpawn,
					ReturnSpawn: props.ReturnSpawn, Cooldown: 0.5,
				}
				s.copyDoorRuntimeState(entity_id, &door)
				if err := s.ecs.Set(entity_id, door); err == nil {
					door_entities[e.ID] = entity_id
				} else {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureLevelEntities: Sublevel door %q: %w", e.ID, err)
			}

		case "transport_door":
			props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
			if err == nil {

				size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
				door := components.Door{
					ID: e.ID, Kind: components.DoorTransport,
					Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
					Link: props.Link, Cooldown: props.Cooldown,
					ExitYaw: e.Transform.Rotation[1] * maths.DegToRad,
				}
				if props.TargetRotation != nil {
					door.DestYaw = props.TargetRotation[1] * maths.DegToRad
				}
				if props.TargetPosition != nil {

					v := props.TargetPosition.Vector()
					door.DestPos = &v

				}
				if props.ExitPosition != nil {

					v := props.ExitPosition.Vector()
					door.ExitPos = &v

				}
				if props.ExitRotation != nil {
					door.ExitYaw = props.ExitRotation[1] * maths.DegToRad
				}
				entity_id := s.entityForSource(e.ID)
				s.copyDoorRuntimeState(entity_id, &door)
				if err := s.ecs.Set(entity_id, door); err == nil {
					door_entities[e.ID] = entity_id
				} else {
					return err
				}

			} else {
				return fmt.Errorf("session.Session.ConfigureLevelEntities: Transport door %q: %w", e.ID, err)
			}

		}
	}
	// Resolve transport links after all doors exist.
	var link_err error
	s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {

		if link_err != nil || d.Kind != components.DoorTransport {
			return
		}
		if d.Link != "" {

			target_entity, ok := door_entities[d.Link]
			if ok == false {

				link_err = fmt.Errorf("session.Session.ConfigureLevelEntities: Transport door %q links to missing door %q", d.ID, d.Link)
				return

			}
			d.DestEntity = target_entity
			target, target_ok := s.ecs.Get[components.Door](target_entity)
			if target_ok == false {

				link_err = fmt.Errorf("session.Session.ConfigureLevelEntities: Transport door %q links to missing door component %q", d.ID, d.Link)
				return

			}
			if d.DestPos == nil {
				if target.ExitPos != nil {

					tp := *target.ExitPos
					d.DestPos = &tp
					d.DestYaw = target.ExitYaw

				} else {

					tp := target.Position
					d.DestPos = &tp
					d.DestYaw = target.Yaw

				}
			}

		}
		if d.DestPos == nil {

			if d.Link == "" && d.ExitPos != nil {

				if d.Cooldown < 0 {
					d.Cooldown = 0
				}
				return // exit-only gateway: arrival point for another door

			}
			link_err = fmt.Errorf("session.Session.ConfigureLevelEntities: Transport door %q has no destination", d.ID)
			return

		}
		if d.Cooldown < 0 {
			d.Cooldown = 0
		}

	})
	if link_err == nil {

		if entry_spawn != "" {
			for _, e := range level.Entities {
				if e.ID == entry_spawn {

					for _, a := range s.actorList() {
						if a.Kind == KindKeen && a.Owner == 0 {

							a.Position = e.Transform.Position.Vector()
							a.Yaw = e.Transform.Rotation[1] * maths.DegToRad
							a.Velocity = maths.Vec3{}
							break

						}
					}
					break

				}
			}
		}
		return nil

	} else {
		return link_err
	}

}

// copyDoorRuntimeState preserves entry/cooldown state across live patches.
func (s *Session) copyDoorRuntimeState(entity_id ecs.EntityID, door *components.Door) {

	old, ok := s.ecs.Get[components.Door](entity_id)
	if ok == false {
		return
	}
	door.Inside = old.Inside
	door.Cooldowns = old.Cooldowns

}

// Doors returns read-only transport/exit door state.
func (s *Session) Doors() []DoorView {

	out := make([]DoorView, 0)
	if (s == nil || s.ecs == nil) == false {

		s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {

			var dest *maths.Vec3
			if d.DestPos != nil {

				v := *d.DestPos
				dest = &v

			}
			out = append(out, DoorView{
				ID: d.ID, Position: d.Position, Yaw: d.Yaw,
				Volume: d.Volume, Radius: d.Radius, Link: d.Link,
				DestPos: dest, DestYaw: d.DestYaw,
				Transport: d.Kind == components.DoorTransport,
			})

		})
		return out

	} else {
		return out
	}

}

// KeyDoors returns read-only keycard door state for rendering and clients.
func (s *Session) KeyDoors() []KeyDoorView {

	out := make([]KeyDoorView, 0)
	if (s == nil || s.ecs == nil) == false {

		s.ecs.Store[components.KeyDoor]().Each(func(entity_id ecs.EntityID, d *components.KeyDoor) {
			out = append(out, KeyDoorView{
				ID: d.ID, Position: d.Position, Yaw: d.Yaw, Size: d.Size,
				Radius: d.Radius, Key: d.Key, Card: d.Card, Open: d.Open,
			})
		})

	}
	return out

}

// Pickups returns read-only pickup state for rendering and clients.
func (s *Session) Pickups() []PickupView {

	out := make([]PickupView, 0)
	if (s == nil || s.ecs == nil) == false {

		s.ecs.Store[components.Pickup]().Each(func(entity_id ecs.EntityID, p *components.Pickup) {

			card := ""
			if _, ok := levels.KeyCardByID(keyCardPickupAlias(strings.ToLower(strings.TrimSpace(p.Item)))); ok == true {
				card, _ = levels.KeyCardID(keyCardPickupAlias(strings.ToLower(strings.TrimSpace(p.Item))))
			}
			out = append(out, PickupView{
				ID: p.ID, Item: p.Item, Card: card, Position: p.Position, Collected: p.Collected,
			})

		})

	}
	return out

}

// ApplyKeycardState updates replicated key-door open state and pickup
// collection state by authored ID.
func (s *Session) ApplyKeycardState(key_doors []KeyDoorView, pickups []PickupView) {

	if s == nil || s.ecs == nil {
		return
	}
	if len(key_doors) > 0 {

		open_by_id := make(map[string]bool, len(key_doors))
		for _, kd := range key_doors {
			open_by_id[kd.ID] = kd.Open
		}
		s.ecs.Store[components.KeyDoor]().Each(func(entity_id ecs.EntityID, d *components.KeyDoor) {
			if open, ok := open_by_id[d.ID]; ok == true {
				d.Open = open
			}
		})

	}
	if len(pickups) > 0 {

		collected_by_id := make(map[string]bool, len(pickups))
		for _, p := range pickups {
			collected_by_id[p.ID] = p.Collected
		}
		s.ecs.Store[components.Pickup]().Each(func(entity_id ecs.EntityID, p *components.Pickup) {
			if collected, ok := collected_by_id[p.ID]; ok == true {
				p.Collected = collected
			}
		})

	}

}

// TakeTransition returns and clears any pending level transition.
func (s *Session) TakeTransition() *Transition {

	if s.pendingTransit != nil {

		t := *s.pendingTransit
		s.pendingTransit = nil
		return &t

	} else {
		return nil
	}

}

// CheckpointID returns the active checkpoint entity ID for an actor, if any.
func (s *Session) CheckpointID(actor ActorID) string {
	return s.savedCheck[actor].ID
}

func (s *Session) clearDoorInsideFor(actor ActorID) {

	if s.ecs == nil {
		return
	}
	s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {
		if d.Inside != nil {
			delete(d.Inside, uint32(actor))
		}
	})

}

func (s *Session) updateLevelTriggers(dt float32) {

	checkpoints := s.ecs.Store[components.Checkpoint]()
	doors := s.ecs.Store[components.Door]()
	switches := s.ecs.Store[components.Switch]()
	if checkpoints.Len() == 0 && doors.Len() == 0 && switches.Len() == 0 {
		return
	}
	// Advance per-door cooldown timers.
	doors.Each(func(entity_id ecs.EntityID, d *components.Door) {
		for actor_id, remaining := range d.Cooldowns {
			if remaining -= dt; remaining <= 0 {
				delete(d.Cooldowns, actor_id)
			} else {
				d.Cooldowns[actor_id] = remaining
			}
		}
	})
	switches.Each(func(entity_id ecs.EntityID, sw *components.Switch) {
		if sw.CooldownTimer > 0 {

			sw.CooldownTimer -= dt
			if sw.CooldownTimer < 0 {
				sw.CooldownTimer = 0
			}

		}
	})
	for _, a := range s.actorList() {

		if a.Alive == false || a.Effect.Kind == EffectFrozen || a.Kind != KindKeen || a.Owner < 0 {
			continue
		}
		point_hits := s.triggerPointEntities(a.Position)
		has_physics := s.hasPhysicsTriggers()
		// Checkpoints activate once per actor as they enter the volume.
		checkpoints.Each(func(entity_id ecs.EntityID, cp *components.Checkpoint) {

			if has_physics == true {
				if point_hits[entity_id] == false {

					return
				}
			} else if insideVolume(a.Position, cp.Position, cp.Volume, cp.Radius) == false {
				return
			}
			if prev, ok := s.savedCheck[a.ID]; ok && prev.ID == cp.ID {
				return
			}
			state := checkpointState{
				ID: cp.ID, Position: cp.Position, Yaw: a.Yaw,
				Health: a.Health, Magazine: a.Magazine, SaveState: cp.SaveState,
			}
			if s.sharedCheckpoints == true {
				for _, teammate := range s.actorList() {

					if teammate.Kind != KindKeen {

						continue
					}
					shared := state
					shared.Yaw = teammate.Yaw
					shared.Health = teammate.Health
					shared.Magazine = teammate.Magazine
					s.savedCheck[teammate.ID] = shared

				}
			} else {
				s.savedCheck[a.ID] = state
			}
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventCheckpoint, Actor: a.ID, Slot: a.Owner,
				Point: cp.Position,
			})

		})
		doors.Each(func(entity_id ecs.EntityID, d *components.Door) {

			inside := false
			if d.Kind == components.DoorTransport {
				inside = insideDoorTrigger(a.Position, AimDirection(a.Yaw, 0), d)
			} else if has_physics == true {
				inside = point_hits[entity_id]
			} else {
				inside = insideVolume(a.Position, d.Position, d.Volume, d.Radius)
			}
			if d.Kind == components.DoorLevelExit && s.Rules.Encounter != nil && s.wave < len(s.Rules.Encounter.Waves) {
				return
			}
			if d.Inside == nil {
				d.Inside = make(map[uint32]bool)
			}
			was := d.Inside[uint32(a.ID)]
			d.Inside[uint32(a.ID)] = inside
			if inside == false || was {
				return
			}
			if d.Cooldowns != nil {
				if cd := d.Cooldowns[uint32(a.ID)]; cd > 0 {
					return
				}
			}
			switch d.Kind {

			case components.DoorLevelExit, components.DoorSublevel:
				if s.pendingTransit != nil {
					return
				}
				s.pendingTransit = &Transition{
					Level: d.TargetLevel, Spawn: d.TargetSpawn,
					Return: d.ReturnSpawn, Done: d.Kind == components.DoorLevelExit && d.TargetLevel == "",
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventLevelExit, Actor: a.ID, Slot: a.Owner, Point: d.Position,
				})

			case components.DoorTransport:
				if d.DestPos == nil {
					return
				}
				a.Position = *d.DestPos
				a.Velocity = maths.Vec3{}
				a.Momentum = maths.Vec3{}
				a.SupportVelocity = maths.Vec3{}
				out_dir := TransformPortalDirection(AimDirection(a.Yaw, 0), d.Yaw, d.DestYaw)
				if out_dir.LengthSquared() < 1e-8 {
					out_dir = AimDirection(d.DestYaw, 0)
				}
				a.Yaw = YawFromDirection(out_dir)
				a.Dodge.Remaining = 0
				a.Pitch = 0
				a.Grounded = false
				s.clearDoorInsideFor(a.ID)
				if d.Cooldowns == nil {
					d.Cooldowns = make(map[uint32]float32)
				}
				cd := d.Cooldown
				if cd <= 0 {
					cd = 0.5
				}
				d.Cooldowns[uint32(a.ID)] = cd
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventTeleport, Actor: a.ID, Slot: a.Owner,
					Point: a.Position, Direction: AimDirection(a.Yaw, 0),
				})

			}

		})
		switches.Each(func(entity_id ecs.EntityID, sw *components.Switch) {

			inside := false
			if has_physics == true {
				inside = point_hits[entity_id]
			} else {
				inside = insideVolume(a.Position, sw.Position, sw.Volume, sw.Radius)
			}
			if sw.Inside == nil {
				sw.Inside = make(map[uint32]bool)
			}
			was := sw.Inside[uint32(a.ID)]
			sw.Inside[uint32(a.ID)] = inside
			if inside == false || was || sw.CooldownTimer > 0 || (sw.Once && sw.Activated) {
				return
			}
			sw.Activated = true
			sw.CooldownTimer = sw.Cooldown
			s.activateSwitch(sw, a)
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventSwitch, Actor: a.ID, Slot: a.Owner, Point: sw.Position,
			})

		})

	}

}

// DefineObjective registers an objective component entity if not present.
func (s *Session) DefineObjective(id, description string, is_shared bool) ecs.EntityID {

	if (s == nil || id == "") == false {

		if s.ecs == nil {

			s.ecs = ecs.NewWorld()
		}

		if s.objectiveEntities == nil {

			s.objectiveEntities = make(map[string]ecs.EntityID)
		}

		if existing, ok := s.objectiveEntities[id]; ok == false {

			entity_id := s.ecs.Create()
			s.objectiveEntities[id] = entity_id
			completed := s.objectives != nil && s.objectives[id] == true
			_ = s.ecs.Set(entity_id, components.Objective{
				ID: id, Description: description, Shared: is_shared, Completed: completed,
			})
			if completed == false && description != "" {

				// Keep order of defined objectives stable when queried.
			}
			return entity_id

		} else {
			return existing
		}

	} else {
		return 0
	}

}

// Objectives returns all level objectives with runtime completion state.
func (s *Session) Objectives() []ObjectiveView {

	if (s == nil || s.ecs == nil) == false {

		var out []ObjectiveView
		s.ecs.Store[components.Objective]().Each(func(entity_id ecs.EntityID, objective *components.Objective) {

			completed := objective.Completed
			if s.objectives != nil && s.objectives[objective.ID] {

				completed = true
			}
			out = append(out, ObjectiveView{
				ID: objective.ID, Description: objective.Description,
				Shared: objective.Shared, Completed: completed,
			})

		})
		return out

	} else {
		return nil
	}

}

// PatchLevel atomically validates and applies a level document update to the
// running authoritative session and its ECS/physics world. Unchanged entities
// keep their runtime components; changed entities are rebuilt. Invalid patches
// leave the session untouched.
func (s *Session) PatchLevel(store *assets.Store, resolver levels.AssetResolver, registry *levels.Registry, next *levels.Level) (world.PatchResult, error) {

	var result world.PatchResult
	if (s == nil || s.levelWorld == nil || next == nil) == false {

		plan, err := world.PlanPatch(store, s.levelWorld.Level, next, resolver, registry)
		if err == nil {

			result, err = s.levelWorld.ApplyPatch(plan)
			if err == nil {

				if s.LevelID != next.ID || next.PogoAllowed() == false {
					for _, actor := range s.actorList() {
						actor.PogoEnabled, actor.SpecialActive = false, false
					}
				}
				s.LevelID = next.ID
				s.Mode = next.EffectiveMode()
				if next.Rules != nil {

					s.Rules = *next.Rules
				}

				if s.scriptSystem != nil {

					s.scriptSystem.Engine = s.levelWorld.Scripts
				}

				if err := s.configureLevelEntities(next, ""); err == nil {
					if err := s.configureKeenMechanics(next); err == nil {
						return result, nil
					} else {
						return result, err
					}
				} else {
					return result, err
				}

			} else {
				return result, err
			}

		} else {
			return result, err
		}

	} else {
		return result, nil
	}

}

// attachActorPhysicsBody creates the actor's capsule body in the level physics
// world when one is available.
func (s *Session) attachActorPhysicsBody(entity_id ecs.EntityID, actor *Actor) {

	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	profile := actor.Profile()
	body_id := s.levelWorld.Physics.AddBody(physics.Body{
		Owner:    uint64(entity_id),
		Motion:   physics.MotionDynamic,
		Shape:    physics.ShapeCapsule,
		Position: actor.Position,
		Radius:   profile.Radius,
		Height:   profile.Height,
		Mass:     profile.Mass,
		Layer:    physics.LayerActor,
		Mask:     physics.LayerWorld | physics.LayerTrigger | physics.LayerKinematic,
	})
	_ = s.ecs.Set(entity_id, components.Collider{
		Body: body_id, Radius: profile.Radius, Height: profile.Height,
		Layer: physics.LayerActor, Mask: physics.LayerWorld | physics.LayerTrigger | physics.LayerKinematic,
	})

}

// syncActorPhysicsBody keeps the actor body position/velocity aligned with the
// authoritative actor state.
func (s *Session) syncActorPhysicsBody(entity_id ecs.EntityID, actor *Actor) {

	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	collider, ok := s.ecs.Get[components.Collider](entity_id)
	if ok == false || collider.Body == 0 {

		return
	}
	s.levelWorld.Physics.SetBodyPosition(collider.Body, actor.Position)
	if body := s.levelWorld.Physics.Body(collider.Body); body != nil {

		body.Velocity = actor.Velocity
		body.SupportVelocity = actor.SupportVelocity

	}

}

// attachElevatorPhysicsBody creates a kinematic box body for an elevator.
func (s *Session) attachElevatorPhysicsBody(entity_id ecs.EntityID, elevator *components.Elevator) {

	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	body_id := s.levelWorld.Physics.AddBody(physics.Body{
		Owner:       uint64(entity_id),
		Motion:      physics.MotionKinematic,
		Shape:       physics.ShapeBox,
		Position:    elevator.Position,
		HalfExtents: elevator.Size.Scale(0.5),
		Layer:       physics.LayerKinematic,
		Mask:        physics.LayerWorld | physics.LayerActor,
	})
	_ = s.ecs.Set(entity_id, components.Collider{
		Body: body_id, Height: elevator.Size.Y, Layer: physics.LayerKinematic, Mask: physics.LayerWorld | physics.LayerActor,
	})

}

// syncElevatorPhysicsBody updates a moving platform body.
func (s *Session) syncElevatorPhysicsBody(entity_id ecs.EntityID, elevator *components.Elevator) {

	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	collider, ok := s.ecs.Get[components.Collider](entity_id)
	if ok == false || collider.Body == 0 {

		return
	}
	s.levelWorld.Physics.SetBodyPosition(collider.Body, elevator.Position)
	if body := s.levelWorld.Physics.Body(collider.Body); body != nil {

		body.Velocity = elevator.Velocity
	}

}

// snapshotScriptState captures entity variables and tags keyed by stable source
// IDs so snapshots do not depend on runtime ECS slot numbering.
func (s *Session) snapshotScriptState() ([]ScriptVariableView, []ScriptTagView) {

	if (s == nil || s.ecs == nil) == false {

		var variables []ScriptVariableView
		s.ecs.Store[components.Variables]().Each(func(entity_id ecs.EntityID, value *components.Variables) {

			source_id := s.sourceIDForEntity(entity_id)
			if source_id == "" {

				return
			}

			names := make([]string, 0, len(value.Values))
			for name := range value.Values {

				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {

				variables = append(variables, ScriptVariableView{
					Entity: source_id, Name: name, Value: value.Values[name],
				})
			}

		})
		sort.Slice(variables, func(i, j int) bool {

			if variables[i].Entity == variables[j].Entity {
				return variables[i].Name < variables[j].Name
			} else {
				return variables[i].Entity < variables[j].Entity
			}

		})

		var tags []ScriptTagView
		s.ecs.Store[components.Tags]().Each(func(entity_id ecs.EntityID, value *components.Tags) {

			source_id := s.sourceIDForEntity(entity_id)
			if source_id == "" {

				return
			}

			for _, tag := range value.Values {

				tags = append(tags, ScriptTagView{Entity: source_id, Tag: tag})
			}

		})
		sort.Slice(tags, func(i, j int) bool {

			if tags[i].Entity == tags[j].Entity {
				return tags[i].Tag < tags[j].Tag
			} else {
				return tags[i].Entity < tags[j].Entity
			}

		})
		return variables, tags

	} else {
		return nil, nil
	}

}

// sourceIDForEntity returns the authored source ID for an entity.
func (s *Session) sourceIDForEntity(entity_id ecs.EntityID) string {

	if s.levelWorld != nil && s.levelWorld.Builder != nil {
		for source_id, mapped := range s.levelWorld.Entities {
			if mapped == entity_id {

				return source_id
			}
		}
	}
	if identity, ok := s.ecs.Get[components.Identity](entity_id); ok == false {
		return ""
	} else {
		return identity.SourceID
	}

}

// ApplyScriptState replaces replicated script objectives, variables, and tags
// in the session ECS world.
func (s *Session) ApplyScriptState(snap Snapshot) {

	if s == nil {

		return
	}
	if s.ecs == nil {

		s.ecs = ecs.NewWorld()
	}
	s.objectives = make(map[string]bool, len(snap.Objectives))
	s.objectiveOrder = append([]string(nil), snap.Objectives...)
	for _, id := range snap.Objectives {

		s.objectives[id] = true
		entity_id := s.DefineObjective(id, "", true)
		if entity_id != 0 {
			if objective, ok := s.ecs.Get[components.Objective](entity_id); ok == true {
				objective.Completed = true
			}
		}

	}
	for _, variable := range snap.Variables {

		entity_id := s.entityForSource(variable.Entity)
		if variables, ok := s.ecs.Get[components.Variables](entity_id); ok == true {

			variables.Set(variable.Name, variable.Value)
		} else {

			variables := components.Variables{}
			variables.Set(variable.Name, variable.Value)
			_ = s.ecs.Set(entity_id, variables)

		}

	}
	// Clear existing tag components before applying the replicated tag set.
	s.ecs.Store[components.Tags]().Each(func(entity_id ecs.EntityID, value *components.Tags) {
		value.Values = nil
	})
	for _, tag := range snap.Tags {

		entity_id := s.entityForSource(tag.Entity)
		if tags, ok := s.ecs.Get[components.Tags](entity_id); ok == true {

			tags.Add(tag.Tag)
		} else {

			tags := components.Tags{}
			tags.Add(tag.Tag)
			_ = s.ecs.Set(entity_id, tags)

		}

	}
	s.ecs.Store[script.Timers]().Each(func(entity_id ecs.EntityID, timers *script.Timers) {
		timers.Items = nil
	})
	for _, timer_view := range snap.Timers {

		entity_id := s.entityForSource(timer_view.Entity)
		var timer_args script.Args
		if len(timer_view.ArgsJSON) > 0 {

			var raw map[string]any
			if json.Unmarshal(timer_view.ArgsJSON, &raw) == nil {

				timer_args = script.Args(raw)
			}

		}
		timer := script.Timer{
			ID: timer_view.ID, Event: timer_view.Event, Args: timer_args,
			Remaining: timer_view.Remaining, Repeat: timer_view.Repeat,
		}
		if timers, ok := s.ecs.Get[script.Timers](entity_id); ok == true {

			timers.Add(timer)
		} else {

			timers := script.Timers{}
			timers.Add(timer)
			_ = s.ecs.Set(entity_id, timers)

		}

	}
	s.applySpawnedEntities(snap.Spawned)

}

// snapshotScriptTimers captures scheduled script events by source ID.
func (s *Session) snapshotScriptTimers() []ScriptTimerView {

	if (s == nil || s.ecs == nil) == false {

		var out []ScriptTimerView
		s.ecs.Store[script.Timers]().Each(func(entity_id ecs.EntityID, timers *script.Timers) {

			source_id := s.sourceIDForEntity(entity_id)
			if source_id == "" {

				return
			}

			for _, timer := range timers.Items {

				var args_json []byte
				if timer.Args != nil {

					args_json, _ = json.Marshal(map[string]any(timer.Args))
				}

				out = append(out, ScriptTimerView{
					Entity: source_id, ID: timer.ID, Event: timer.Event,
					Remaining: timer.Remaining, Repeat: timer.Repeat, ArgsJSON: args_json,
				})

			}

		})
		sort.Slice(out, func(i, j int) bool {

			if out[i].Entity == out[j].Entity {
				return out[i].ID < out[j].ID
			} else {
				return out[i].Entity < out[j].Entity
			}

		})
		return out

	} else {
		return nil
	}

}

// snapshotSpawnedEntities captures runtime script-spawned prefab entities.
func (s *Session) snapshotSpawnedEntities() []SpawnedEntityView {

	if (s == nil || s.ecs == nil) == false {

		var out []SpawnedEntityView
		s.ecs.Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {

			source_id := s.sourceIDForEntity(entity_id)
			if source_id == "" {

				return
			}

			transform := maths.Transform{Scale: maths.V3(1, 1, 1)}
			if stored, ok := s.ecs.Get[components.Transform](entity_id); ok == true {

				transform = stored.Value
			}

			out = append(out, SpawnedEntityView{
				SourceID: source_id, Prefab: spawned.Prefab, Transform: transform,
				Properties: append([]byte(nil), spawned.Properties...),
			})

		})
		sort.Slice(out, func(i, j int) bool { return out[i].SourceID < out[j].SourceID })
		return out

	} else {
		return nil
	}

}

// applySpawnedEntities synchronizes runtime-spawned prefab entities with a
// replicated snapshot, removing stale local spawns and creating/updating the
// desired set idempotently.
func (s *Session) applySpawnedEntities(views []SpawnedEntityView) {

	if s == nil || s.ecs == nil {

		return
	}

	desired := make(map[string]SpawnedEntityView, len(views))
	for _, view := range views {

		desired[view.SourceID] = view
	}

	type local_spawn struct {
		entity_id ecs.EntityID
		source_id string
	}
	var existing []local_spawn
	s.ecs.Store[components.Spawned]().Each(func(entity_id ecs.EntityID, spawned *components.Spawned) {
		existing = append(existing, local_spawn{entity_id: entity_id, source_id: s.sourceIDForEntity(entity_id)})
	})
	local_by_source := make(map[string]ecs.EntityID, len(existing))
	for _, item := range existing {

		if _, wanted := desired[item.source_id]; wanted == false {

			s.destroyReplicatedEntity(item.entity_id)
			continue

		}

		local_by_source[item.source_id] = item.entity_id

	}
	for source_id, view := range desired {

		if entity_id, ok := local_by_source[source_id]; ok == true {

			if transform, found := s.ecs.Get[components.Transform](entity_id); found == true {

				transform.Reset(view.Transform)
			}

			_ = s.ecs.Set(entity_id, components.Spawned{
				Prefab: view.Prefab, Properties: append([]byte(nil), view.Properties...),
			})
			continue

		}

		if s.levelWorld == nil || s.levelWorld.Builder == nil {

			continue
		}

		var properties any
		if len(view.Properties) > 0 {

			registry := levels.BuiltinRegistry()
			if registry.Has(view.Prefab) == true {

				decoded, err := registry.Decode(view.Prefab, json.RawMessage(view.Properties))
				if err == nil {

					properties = decoded
				}

			}

		}

		created, err := s.levelWorld.Builder.Spawn(view.Prefab, scene.Placement{
			ID: source_id, Prefab: view.Prefab, Transform: view.Transform, Properties: properties,
		})
		if err != nil || len(created) == 0 {

			continue
		}

		_ = s.ecs.Set(created[0], components.Spawned{
			Prefab: view.Prefab, Properties: append([]byte(nil), view.Properties...),
		})

	}

}

// destroyReplicatedEntity removes a spawned entity and its physics body.
func (s *Session) destroyReplicatedEntity(entity_id ecs.EntityID) {

	if collider, ok := s.ecs.Get[components.Collider](entity_id); ok == true && collider.Body != 0 && s.levelWorld != nil && s.levelWorld.Physics != nil {

		s.levelWorld.Physics.RemoveBody(collider.Body)
	}

	s.ecs.Destroy(entity_id)

}

type Session struct {
	wave                 int
	waveActors           map[string]*Actor
	waveHomes            map[string]Actor
	patrols              map[ActorID]SpawnMarker
	plasma               []plasmaBolt
	elderWaves           []elderWave
	pendingElderConjures []elderConjureRequest
	elderConjurer        ElderConjurer
	LevelID              levels.LevelID
	Rules                levels.Rules
	Mode                 levels.Mode
	World                physics.Space
	Config               Config
	friendlyFire         bool
	spawnProtection      float32

	tick     uint64
	time     float32
	nextID   ActorID
	commands []Command
	score    [3]int
	winner   Team
	events   []Event

	savedCheck     map[ActorID]checkpointState
	pendingTransit *Transition

	ecs               *ecs.World
	levelWorld        *world.LevelWorld
	actorEntities     map[ActorID]ecs.EntityID
	scriptSystem      *script.System
	cameraRequests    []camera.Request
	scriptEmitted     []script.Emitted
	scriptsStarted    bool
	objectives        map[string]bool
	objectiveOrder    []string
	objectiveEntities map[string]ecs.EntityID
	sharedCheckpoints bool
	rng               *mathrand.Rand
	scheduler         *ecs.Scheduler
	tickState         tickState
}

// NewFromLevel builds a session from a validated level. Spawn markers are
// read from entities named keen_spawn, yorp_spawn, garg_spawn, and vorticon_spawn.
func NewFromLevel(level *levels.Level, physical_world *physics.Mesh, cfg Config) (*Session, error) {

	if level == nil {
		return nil, errors.New("nil level")
	} else if level.Rules == nil {
		return nil, fmt.Errorf("session.NewFromLevel: Level %q has no explicit rules", level.ID)
	} else {

		mode := level.EffectiveMode()
		descriptor, has_mode := modes.BuiltinRegistry().Get(mode)
		if has_mode == true {

			if len(cfg.Players) > 0 {

				if err := descriptor.ValidatePlayerCount(len(cfg.Players)); err == nil {
					if mode != levels.ModeArena {
						for i, player := range cfg.Players {
							if player.Team == TeamAlien {
								return nil, fmt.Errorf("session.NewFromLevel: Player %d: team alien is only supported in arena mode", i)
							}
						}
					}
				} else {
					return nil, err
				}

			}
			var markers []SpawnMarker
			for _, e := range level.Entities {

				var kind ActorKind
				slot := 0
				switch e.Type {

				case "keen_spawn":
					kind = KindKeen
					props, perr := levels.DecodeEntityProps[levels.SpawnProps](e)
					if perr == nil {
						slot = props.Slot
					} else {
						return nil, fmt.Errorf("session.NewFromLevel: keen_spawn %q: %w", e.ID, perr)
					}

				case "yorp_spawn":
					kind = KindYorp

				case "robot_spawn":
					kind = KindRobot

				case "garg_spawn":
					kind = KindGarg

				case "vorticon_spawn", "vorticon_guard_spawn":
					kind = KindVorticon

				case "vorticon_grunt_spawn":
					kind = KindVorticonGrunt

				case "vorticon_ninja_spawn":
					kind = KindVorticonNinja

				case "vorticon_woman_spawn":
					kind = KindVorticonWoman

				case "vorticon_elder_spawn":
					kind = KindVorticonElder

				default:
					continue

				}
				markers = append(markers, SpawnMarker{
					Kind: kind, Position: e.Transform.Position.Vector(),
					Yaw: e.Transform.Rotation[1] * maths.DegToRad, Slot: slot,
				})

			}
			if level.Rules.FriendlyFire != nil {

				cfg.FriendlyFire = *level.Rules.FriendlyFire
			}
			if level.Rules.Encounter != nil {

				counts := make(map[ActorKind]int)
				for _, m := range markers {
					counts[m.Kind]++
				}
				cfg.VorticonCount = counts[KindVorticonGuard]
				cfg.VorticonNinjaCount = counts[KindVorticonNinja]
				cfg.VorticonGruntCount = counts[KindVorticonGrunt]
				cfg.VorticonWomanCount = counts[KindVorticonWoman]

			}
			s, err := New(cfg, physical_world, *level.Rules, level.Spawn.Position.Vector(), markers)
			if err == nil {

				s.LevelID = level.ID
				s.Mode = mode
				s.prepareEncounter(level)
				// Authored Elder markers spawn exactly one neutral Elder each.
				// They are never part of the random hostile Vorticon spawner.
				for _, marker := range markers {

					if marker.Kind != KindVorticonElder {
						continue
					}
					elder := s.spawnActor(KindVorticonElder, TeamNone, -1, "Vorticon Elder", marker.Position, true)
					elder.Yaw = marker.Yaw
					elder.ElderHome = marker.Position
					elder.ElderPatrolYaw = marker.Yaw
					elder.ElderPatrolTimer = 2.4
					elder.ElderConjureTimer = ElderConjureFirstTime + float32((uint32(elder.ID)%4))*1.25

				}
				if level.Rules.SharedCheckpoints != nil {
					s.sharedCheckpoints = level.Rules.SharedCheckpointsEnabled()
				} else {
					s.sharedCheckpoints = modes.BuiltinRegistry().Resolve(mode).SharedCheckpoints
				}
				built, build_err := world.BuildEntities(level, physics.NewWorld(physical_world))
				if build_err == nil {

					s.attachLevelWorld(built)
					s.World = built.Physics.FilteredSpace(physics.LayerWorld | physics.LayerKinematic)
					if err := s.configureLevelEntities(level, cfg.EntrySpawn); err == nil {
						if err := s.configureKeenMechanics(level); err == nil {

							// Levels with batteries use a finite reserve instead of
							// the unlimited practice supply. Campaign loadouts override it.
							for _, pickup := range s.Pickups() {
								if strings.EqualFold(strings.TrimSpace(pickup.Item), "battery") == true {

									for _, actor := range s.actorList() {
										if actor.Kind == KindKeen {
											actor.Ammo = 0
										}
									}
									break

								}
							}

							for _, objective := range level.Objectives {
								s.DefineObjective(objective.ID, objective.Description, objective.Shared)
							}
							return s, nil

						} else {
							return nil, err
						}
					} else {
						return nil, err
					}

				} else {
					return nil, build_err
				}

			} else {
				return nil, err
			}

		} else {
			return nil, fmt.Errorf("session.NewFromLevel: Level %q has unsupported mode %q", level.ID, mode)
		}

	}

}

// New creates a session with all human slots and bots already spawned.
func New(cfg Config, world *physics.Mesh, rules levels.Rules, fallback_spawn maths.Vec3, markers []SpawnMarker) (*Session, error) {

	for i := range cfg.Players {

		if cfg.Players[i].Team == TeamNone {
			cfg.Players[i].Team = TeamKeen
		}
		if (cfg.Players[i].Team != TeamKeen && cfg.Players[i].Team != TeamAlien) == false {
			if cfg.Players[i].Name == "" {
				cfg.Players[i].Name = fmt.Sprintf("Keen %d", i+1)
			}
		} else {
			return nil, fmt.Errorf("session.New: Player %d: unsupported team %q", i, cfg.Players[i].Team)
		}

	}
	if cfg.YorpCount < 0 {
		cfg.YorpCount = 0
	}
	if cfg.GargCount < 0 {
		cfg.GargCount = 0
	}
	if cfg.VorticonCount < 0 {
		cfg.VorticonCount = 0
	}
	if cfg.RandomVorticonCount < 0 {
		cfg.RandomVorticonCount = 0
	}
	if cfg.RandomVorticonCount > 2 {
		cfg.RandomVorticonCount = 2
	}
	seed := int64(cfg.Seed)
	if seed == 0 {
		seed = 1
	}
	s := &Session{
		Rules:           rules,
		World:           world,
		Config:          cfg,
		commands:        make([]Command, len(cfg.Players)),
		savedCheck:      make(map[ActorID]checkpointState),
		objectives:      make(map[string]bool),
		friendlyFire:    cfg.FriendlyFire || rules.FriendlyFireEnabled(),
		spawnProtection: -1,
		ecs:             ecs.NewWorld(),
		actorEntities:   make(map[ActorID]ecs.EntityID),
		rng:             mathrand.New(mathrand.NewSource(seed)),
	}
	if rules.SpawnProtection != nil {

		s.spawnProtection = rules.SpawnProtectionDuration(0)
	}
	for _, m := range markers {
		s.addSpawnMarkerEntity(m)
	}
	if len(s.spawnMarkersFor(KindKeen)) == 0 {
		s.addSpawnMarkerEntity(SpawnMarker{Kind: KindKeen, Position: fallback_spawn})
	}
	nav_grids := make(sessionNavGrids)
	bots := []struct {
		kind  ActorKind
		count int
		name  string
	}{
		{KindYorp, cfg.YorpCount, "Yorp"}, {KindGarg, cfg.GargCount, "Garg"}, {KindRobot, cfg.RobotCount, "Robot"},
		{KindVorticonGuard, cfg.VorticonCount, "Vorticon Guard"},
		{KindVorticonGrunt, cfg.VorticonGruntCount, "Vorticon Grunt"},
		{KindVorticonNinja, cfg.VorticonNinjaCount, "Vorticon Ninja"},
		{KindVorticonWoman, cfg.VorticonWomanCount, "Vorticon Mother"},
	}
	for _, bot := range bots {
		if bot.count > 0 {
			nav_grids[bot.kind] = buildNavGrid(world, profiles[bot.kind])
		}
	}
	if cfg.RandomVorticonCount > 0 {
		for _, kind := range []ActorKind{KindVorticonGuard, KindVorticonGrunt, KindVorticonNinja, KindVorticonWoman} {
			if _, ok := nav_grids[kind]; ok == false {
				nav_grids[kind] = buildNavGrid(world, profiles[kind])
			}
		}
	}
	s.ecs.SetResource(nav_grids)
	s.ecs.SetResource(sessionBotCursor{values: make(map[ActorKind]int)})
	for slot, pc := range cfg.Players {

		marker := s.chooseSpawnMarker(KindKeen, pc.Team, slot, nil)
		a := s.spawnActor(KindKeen, pc.Team, slot, pc.Name, marker.Position, true)
		a.Yaw = marker.Yaw

	}
	for _, bot := range bots {
		for i := 0; i < bot.count; i++ {

			marker := s.chooseSpawnMarker(bot.kind, TeamAlien, -1, nil)
			a := s.spawnActor(bot.kind, TeamAlien, -1, bot.name, marker.Position, true)
			a.Yaw = marker.Yaw
			if bot.kind == KindRobot && rules.PatrolDistance > 0 {

				if s.patrols == nil {
					s.patrols = make(map[ActorID]SpawnMarker)
				}
				s.patrols[a.ID] = marker

			}

		}
	}
	for i := 0; i < cfg.RandomVorticonCount; i++ {

		kind := s.randomVorticonKind()
		marker := s.chooseSpawnMarker(kind, TeamAlien, -1, nil)
		a := s.spawnActor(kind, TeamAlien, -1, vorticonDisplayName(kind), marker.Position, true)
		a.Yaw = marker.Yaw

	}
	s.initSystems()
	return s, nil

}

func (s *Session) spawnActor(kind ActorKind, team Team, owner int, name string, pos maths.Vec3, is_initial bool) *Actor {

	p := profiles[kind]
	a := &Actor{
		ID: s.nextID, Kind: kind, Team: team, Owner: owner, Name: name,
		Position: pos, Alive: true, Health: p.MaxHealth, MaxHealth: p.MaxHealth,
		Charge: ChargeNone,
	}
	s.nextID++
	if kind == KindKeen {

		a.Weapon = rifle
		a.Magazine = rifle.Magazine
		a.Ammo = -1 // practice reserve; the HUD renders -1 as infinite
		if s.Rules.AmmoMode == "disabled" {
			a.Magazine, a.Ammo = 0, 0
		}
		a.SpawnProtection = s.spawnProtectionFor(1.5)
		a.Yaw = 0

	} else {

		a.SpawnProtection = s.spawnProtectionFor(1.0)
		a.Yaw = float32(math.Pi)
		a.VoiceCooldown = 2.5 + float32((uint32(a.ID)*37)%45)/10
		if kind == KindVorticonElder {

			a.Team = TeamNone
			a.ElderHome = pos
			a.ElderPatrolYaw = a.Yaw
			a.ElderPatrolTimer = 2.4
			a.ElderConjureTimer = ElderConjureFirstTime

		}

	}
	s.attachActorEntity(a)
	ev_type := EventSpawn
	if is_initial == false {
		ev_type = EventRespawn
	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: ev_type, Actor: a.ID, Slot: owner, Team: team,
		Point: pos,
	})
	return a

}

func (s *Session) chooseSpawn(kind ActorKind, team Team, slot int, exclude *Actor) maths.Vec3 {
	return s.chooseSpawnMarker(kind, team, slot, exclude).Position
}

func (s *Session) chooseSpawnMarker(kind ActorKind, team Team, slot int, exclude *Actor) SpawnMarker {

	list := s.spawnMarkersFor(kind)
	if kind == KindKeen {

		if len(list) != 0 {

			// Explicit slot properties (1..4) take priority over list order.
			want_slot := slot + 1
			if slot >= 0 {
				for _, marker := range list {
					if marker.Slot == want_slot {
						return marker
					}
				}
			}
			idx := slot
			if idx < 0 {
				idx = int(s.nextID)
			}
			if idx < 0 {
				idx = -idx
			}
			return list[idx%len(list)]

		} else {
			return SpawnMarker{Kind: KindKeen}
		}

	}
	if len(list) == 0 {

		// Fall back to the far end of the Keen spawn list or the level spawn.
		keens := s.spawnMarkersFor(KindKeen)
		if len(keens) <= 0 {
			return SpawnMarker{Kind: kind}
		} else {
			return keens[len(keens)-1]
		}

	}
	if len(list) != 1 {

		// Rotate through the authored spawn markers so nest, side-tunnel, and
		// central-tunnel entrances all feed the arena. Skip a marker that would
		// drop a bot almost on top of an enemy; if every marker is that close,
		// take the next one in rotation anyway.
		safe_radius := float32(9)
		if kind == KindGarg {
			safe_radius = 12
		}
		cursor, _ := s.ecs.Resource[sessionBotCursor]()
		if cursor == nil {

			cursor = &sessionBotCursor{values: make(map[ActorKind]int)}
			s.ecs.SetResource(*cursor)

		}
		start := cursor.values[kind] % len(list)
		for offset := 0; offset < len(list); offset++ {

			idx := (start + offset) % len(list)
			candidate := list[idx]
			too_close := false
			for _, a := range s.actorList() {

				if a.Alive == false || a.Team != team.EnemyTeam() || a == exclude {
					continue
				}
				if candidate.Position.Sub(a.Position).Length() < safe_radius {

					too_close = true
					break

				}

			}
			if too_close == true {
				continue
			}
			cursor.values[kind] = idx + 1
			return candidate

		}
		cursor.values[kind] = start + 1
		return list[start]

	} else {
		return list[0]
	}

}

func (s *Session) SetCommand(slot int, cmd Command) {

	if slot < 0 || slot >= len(s.commands) {
		return
	}
	if cmd.Pitch > 1.5 {
		cmd.Pitch = 1.5
	}
	if cmd.Pitch < -1.5 {
		cmd.Pitch = -1.5
	}
	s.commands[slot] = cmd

}

func (s *Session) ActorByOwner(slot int) *Actor {

	for _, a := range s.actorList() {
		if a.Owner == slot && a.Kind == KindKeen {
			return a
		}
	}
	return nil

}

func (s *Session) Actor(id ActorID) *Actor {

	if s == nil {
		return nil
	}
	if entity_id, ok := s.actorEntities[id]; ok == true {
		if actor, found := s.ecs.Get[*Actor](entity_id); found == true {
			return *actor
		}
	}
	for _, a := range s.actorList() {
		if a.ID == id {
			return a
		}
	}
	return nil

}

// Actors returns a copy of the actor pointer slice. The actors themselves are
// owned by the session ECS world and must be treated as read-only by callers.
func (s *Session) Actors() []*Actor {
	return append([]*Actor(nil), s.actorList()...)
}

func (s *Session) Tick() uint64 { return s.tick }

func (s *Session) Time() float32 { return s.time }

func (s *Session) Winner() Team { return s.winner }

func (s *Session) Score(team Team) int {

	if int(team) < len(s.score) {
		return s.score[team]
	} else {
		return 0
	}

}

func (s *Session) Snapshot() Snapshot {

	snap := Snapshot{Tick: s.tick, Time: s.time, Score: s.score, Winner: s.winner, Elevators: s.Elevators(), KeyDoors: s.KeyDoors(), Pickups: s.Pickups()}
	snap.Objectives = append([]string(nil), s.objectiveOrder...)
	snap.Variables, snap.Tags = s.snapshotScriptState()
	snap.Timers = s.snapshotScriptTimers()
	snap.Spawned = s.snapshotSpawnedEntities()
	actors := s.actorList()
	snap.Actors = make([]Actor, len(actors))
	for i, a := range actors {

		snap.Actors[i] = *a
		snap.Actors[i].path = nil

	}
	return snap

}

// Step advances the simulation by dt seconds and returns the events emitted
// during the tick. Behaviors run as deterministic ECS systems.
func (s *Session) Step(dt float32) []Event {

	if dt > 0 {

		if dt > 0.1 {
			dt = 0.1
		}
		s.events = s.events[:0]
		s.tickState.dt = dt
		if s.scheduler != nil {
			if err := s.scheduler.Step(s.ecs, dt); err != nil {
				s.events = append(s.events, Event{Tick: s.tick, Type: "system_error", Point: maths.Vec3{}})
			}
		}
		// Install queued conjure transactions only after all simulation systems
		// have finished iterating this tick's actor and component collections.
		s.flushElderConjures()
		if s.Rules.Encounter != nil {
			s.stepEncounter()
		}
		s.tick++
		s.time += dt
		return append([]Event(nil), s.events...)

	} else {
		return nil
	}

}

// Reuse a fixed actor pool so the renderer and ECS keep stable identities.
func (s *Session) prepareEncounter(level *levels.Level) {

	if s.Rules.Encounter == nil {
		return
	}
	s.wave = -1
	s.waveActors = make(map[string]*Actor)
	s.waveHomes = make(map[string]Actor)
	pool := make(map[string][]*Actor)
	for _, a := range s.actorList() {
		if a.Kind.IsVorticon() == true {

			kind := a.Kind.String() + "_spawn"
			pool[kind] = append(pool[kind], a)

		}
	}
	for _, e := range level.Entities {

		group := pool[e.Type]
		if len(group) == 0 {
			continue
		}
		a := group[0]
		pool[e.Type] = group[1:]
		a.Position = e.Transform.Position.Vector()
		a.Yaw = e.Transform.Rotation[1] * maths.DegToRad
		s.waveHomes[e.ID] = *a
		s.waveActors[e.ID] = a
		a.Alive = false
		a.Position.Y = -1000

	}

}

// WaveStatus reports zero before activation and total+1 after victory.
func (s *Session) WaveStatus() (current, total, remaining int) {

	if e := s.Rules.Encounter; e != nil {

		total = len(e.Waves)
		current = s.wave + 1
		if s.wave >= 0 && s.wave < total {
			for _, id := range e.Waves[s.wave] {
				if s.waveActors[id].Alive == true {
					remaining++
				}
			}
		}

	}
	return

}

func (s *Session) stepEncounter() {

	e := s.Rules.Encounter
	if s.wave >= len(e.Waves) {
		return
	}
	player := s.ActorByOwner(0)
	if player == nil || player.Alive == false {
		return
	}
	if s.wave < 0 {
		if insideVolume(player.Position, e.Start.Vector(), e.Size.Vector(), 0) == false {
			return
		}
	} else if _, _, left := s.WaveStatus(); left > 0 {
		return
	}
	s.wave++
	if s.wave == len(e.Waves) {

		s.ecs.Store[components.KeyDoor]().Each(func(_ ecs.EntityID, d *components.KeyDoor) {
			if d.ID == e.Gate {

				d.Open = true
				s.events = append(s.events, Event{Tick: s.tick, Type: EventDoorOpen, Name: d.ID, Actor: player.ID, Point: d.Position})

			}
		})
		return

	}
	if s.wave > 0 {

		player.Health = min(player.MaxHealth, player.Health+35)
		if player.Ammo >= 0 && s.Rules.AmmoMode != "disabled" {
			player.Ammo += 120
		}
		player.SpawnProtection = 2

	}
	for _, id := range e.Waves[s.wave] {

		a := s.waveActors[id]
		*a = s.waveHomes[id]
		a.SpawnProtection = .5
		s.events = append(s.events, Event{Tick: s.tick, Type: EventRespawn, Actor: a.ID, Slot: a.Owner, Team: a.Team, Point: a.Position})

	}

}

// AddSystem appends an additional deterministic system to the session
// scheduler. Systems run in ascending Order after the built-in phases.
func (s *Session) AddSystem(system ecs.System) {

	if s == nil || system == nil || s.scheduler == nil {

		return
	}

	s.scheduler.Add(system)

}

func (s *Session) moveActor(a *Actor, cmd Command, dt float32, is_pole_active bool) bool {

	wish := a.movementInput(cmd, dt)
	charging := a.Kind == KindGarg && a.Charge == ChargeDashing
	was_airborne := a.Grounded == false
	down_speed := -a.Velocity.Y - a.Momentum.Y
	prev_y := a.Position.Y
	blocked := stepActorMovementMode(s.World, a, wish, cmd.Jump, charging, dt, cmd.Climb, is_pole_active)
	s.applyElevatorSupport(a, prev_y)
	if a.Kind == KindKeen && was_airborne && a.Grounded && a.SpecialActive == false && a.SpawnProtection <= 0 {

		// Relative to the landing surface. A normal jump lands at 9.5 m/s.
		impact := down_speed + a.SupportVelocity.Y
		if impact > 14 {

			damage := min(a.Health, int((impact-14)*5)+1)
			a.Health -= damage
			a.HitFlash = .16
			s.events = append(s.events, Event{Type: EventHit, Tick: s.tick, Target: a.ID, Amount: damage, Point: a.Position})
			if a.Health <= 0 {

				a.Alive = false
				a.RespawnTimer = a.Profile().RespawnTime
				s.events = append(s.events, Event{Type: EventKill, Tick: s.tick, Target: a.ID, Point: a.Position})

			}

		}

	}
	return blocked

}

func (s *Session) resolveActorCollisions() {

	actors := s.actorList()
	if s.hasPhysicsTriggers() == true && s.levelWorld.Physics != nil {

		for _, actor := range actors {

			if actor.Alive == false {
				continue
			}
			if entity_id, ok := s.actorEntities[actor.ID]; ok == true {
				s.syncActorPhysicsBody(entity_id, actor)
			}

		}
		s.levelWorld.Physics.SeparateDynamicBodies(physics.LayerActor, 3)
		for _, actor := range actors {

			if actor.Alive == false {
				continue
			}
			entity_id, ok := s.actorEntities[actor.ID]
			if ok == false {
				continue
			}
			collider, found := s.ecs.Get[components.Collider](entity_id)
			if found == false || collider.Body == 0 {
				continue
			}
			body := s.levelWorld.Physics.Body(collider.Body)
			if body != nil && actor.Effect.Kind != EffectFrozen {
				actor.Position = body.Position
			}

		}
		return

	}
	alive := make([]int, 0, len(actors))
	for i, a := range actors {
		if a.Alive == true {
			alive = append(alive, i)
		}
	}
	for iter := 0; iter < 3; iter++ {

		any_pushed := false
		for ii := 0; ii < len(alive); ii++ {

			a := actors[alive[ii]]
			pa := profiles[a.Kind]
			for jj := ii + 1; jj < len(alive); jj++ {

				b := actors[alive[jj]]
				pb := profiles[b.Kind]
				// Ignore pairs whose vertical spans do not overlap; a character
				// jumping over another should not be shoved sideways.
				if a.Position.Y+pa.Height <= b.Position.Y+0.02 || b.Position.Y+pb.Height <= a.Position.Y+0.02 {
					continue
				}
				dx := a.Position.X - b.Position.X
				dz := a.Position.Z - b.Position.Z
				min_dist := pa.Radius + pb.Radius
				dist_sq := dx*dx + dz*dz
				if dist_sq >= min_dist*min_dist {
					continue
				}
				var nx, nz float32
				dist := float32(math.Sqrt(float64(dist_sq)))
				if dist > 1e-4 {
					nx, nz = dx/dist, dz/dist
				} else {
					// Deterministic fallback for perfectly overlapping spawns.
					if a.ID < b.ID {
						nx = 1
					} else {
						nx = -1
					}
				}
				pen := min_dist - dist
				inv_a, inv_b := 1/pa.Mass, 1/pb.Mass
				if a.Effect.Kind == EffectFrozen {
					inv_a = 0
				}
				if b.Effect.Kind == EffectFrozen {
					inv_b = 0
				}
				total := inv_a + inv_b
				if total <= 0 {
					continue
				}
				move_a := pen * (inv_a / total)
				move_b := pen * (inv_b / total)
				a.Position.X += nx * move_a
				a.Position.Z += nz * move_a
				b.Position.X -= nx * move_b
				b.Position.Z -= nz * move_b
				any_pushed = true

			}

		}
		// Keep any actor pushed by another actor out of static geometry.
		for _, idx := range alive {

			a := actors[idx]
			if s.World == nil {
				continue
			}
			p := profiles[a.Kind]
			capsule, hit := s.World.ResolveCapsule(profileCapsule(p, a.Position))
			if hit == true {
				a.Position = capsule.A.Sub(mathsV3(0, p.Radius, 0))
			}

		}
		if any_pushed == false {
			break
		}

	}

}

func (s *Session) endCharge(a *Actor) {

	if a.Charge != ChargeDashing {
		return
	}
	a.Charge = ChargeRecover
	a.ChargeTimer = GargChargeRecover
	a.Velocity.X = 0
	a.Velocity.Z = 0
	s.events = append(s.events, Event{Tick: s.tick, Type: EventChargeEnd, Actor: a.ID})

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

		a.AlertTimer = max(0, a.AlertTimer-dt)
		a.thawImmunity = max(0, a.thawImmunity-dt)
		if a.Effect.Kind != 0 {
			a.Effect.Age += dt
		}
		if a.FireCooldown > 0 {
			a.FireCooldown -= dt
		}
		if a.AttackCooldown > 0 {
			a.AttackCooldown -= dt
		}
		if a.leapCooldown > 0 {
			a.leapCooldown -= dt
		}
		if a.burnTicks > 0 {
			s.tickBurn(a, dt)
		}
		if a.SpawnProtection > 0 {
			a.SpawnProtection -= dt
		}
		if a.HitFlash > 0 {
			a.HitFlash -= dt
		}
		if a.Reloading == true {

			a.ReloadTimer -= dt
			if a.ReloadTimer <= 0 {

				a.Reloading = false
				a.ReloadTimer = 0
				s.fillMagazine(a)
				s.events = append(s.events, Event{Tick: s.tick, Type: EventReloadDone, Actor: a.ID, Slot: a.Owner})

			}

		}
		if a.Alive == false {

			if s.Rules.Encounter != nil && a.Kind.IsVorticon() {
				continue
			}
			a.RespawnTimer -= dt
			if a.RespawnTimer <= 0 && a.Kind != KindVorticonElder {

				marker := s.chooseSpawnMarker(a.Kind, a.Team, a.Owner, a)
				if a.Kind == KindKeen {
					marker = s.chooseSpawnMarker(KindKeen, a.Team, a.Owner, a)
				}
				pos := marker.Position
				yaw := marker.Yaw
				health := a.MaxHealth
				magazine := a.Weapon.Magazine
				if a.Kind == KindKeen {
					if cp, ok := s.savedCheck[a.ID]; ok == true {

						pos = cp.Position
						yaw = cp.Yaw
						if cp.SaveState == true {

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
				a.Effect = ActorEffect{}
				a.thawImmunity = 0
				a.Dodge = DodgeState{}
				a.SpecialActive, a.Boosted = false, false
				a.BounceTime, a.BoostBuffer = 0, 0
				a.Health = health
				a.Grounded = false
				a.Reloading = false
				a.ReloadTimer = 0
				a.FireCooldown = 0
				a.AttackCooldown = 0
				a.burstLeft = 0
				a.leapCooldown, a.burnTicks, a.burnTimer, a.burnSource = 0, 0, 0, 0
				a.Charge = ChargeNone
				a.ChargeTimer = 0
				a.ChargeHit = false
				a.Focus = 0
				a.AlertTimer, a.noticed = 0, 0
				a.RobotState = RobotPatrol
				a.RobotAimTimer = 0
				a.RobotLostTimer = 0
				a.RobotLastSeen = maths.Vec3{}
				a.path = nil
				a.repathTimer = 0
				a.SpawnProtection = s.spawnProtectionFor(1.5)
				s.clearDoorInsideFor(a.ID)
				if a.Kind != KindKeen {
					a.SpawnProtection = s.spawnProtectionFor(1.0)
				}
				if a.Kind == KindKeen {

					a.Magazine = magazine
					if s.Rules.AmmoMode == "disabled" {
						a.Magazine, a.Ammo = 0, 0
					}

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

		if a.Kind == KindVorticonElder {

			target := s.actorByID(elderDebtTarget(a.Focus))
			if target == nil || target.Alive == false {
				a.settleInvalidFocus()
			}
			continue

		}
		if a.Focus == 0 || a.Kind == KindRobot {
			continue
		}
		var target *Actor
		for _, t := range s.actorList() {
			if t.ID+1 == a.Focus {

				target = t
				break

			}
		}
		if target == nil || target.Alive == false {
			a.Focus = 0
		}

	}
	for _, a := range s.actorList() {

		if a.Alive == false || a.Owner >= 0 || (a.Kind != KindYorp && a.Kind != KindGarg) {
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
		ev_type := EventYorpVoice
		if a.Kind == KindGarg {
			ev_type = EventGargVoice
		}
		s.events = append(s.events, Event{
			Tick: s.tick, Type: ev_type, Actor: a.ID, Target: target.ID, Team: a.Team,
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

		if a.Alive == false || a.Effect.Kind == EffectFrozen {

			if a.Alive == true {
				s.stepFrozen(a)
			}
			s.tickState.cmds[i] = Command{}
			s.tickState.firing[i] = false
			s.tickState.reload[i] = false
			continue

		}
		if a.Owner >= 0 {

			cmd := s.commands[a.Owner]
			if s.Rules.AmmoMode == "disabled" {
				cmd.Fire, cmd.Reload = false, false
			}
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

		if a.Alive == false || a.Effect.Kind == EffectFrozen {

			s.tickState.blockedCharge[i] = false
			continue

		}
		pole_active := s.actorOnPole(a)
		s.tickState.blockedCharge[i] = s.moveActor(a, s.tickState.cmds[i], dt, pole_active)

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

	for i, a := range s.actorList() {

		if a.Alive == false || a.Effect.Kind == EffectFrozen || a.Kind != KindKeen || a.Owner < 0 {
			continue
		}
		s.updateHumanWeapon(a, s.tickState.cmds[i])

	}
	s.advancePlasma(dt)
	s.stepElderWaves(dt)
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

	if s.scriptSystem != nil {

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

	} else {
		return nil
	}

}

// stepFinalize handles world falls and synchronizes ECS actor components.
func (s *Session) stepFinalize(dt float32) error {

	_ = dt
	for _, a := range s.actorList() {
		if a.Alive && a.Position.Y < -60 {

			if a.Kind == KindVorticonElder {
				// Environmental falls never consume Elder hits; return him to his
				// authored home instead of killing or respawning him.
				a.Position = a.ElderHome
				a.Velocity = maths.Vec3{}
				a.Momentum = maths.Vec3{}
				a.SupportVelocity = maths.Vec3{}
				continue

			}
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

	if (s != nil && s.spawnProtection >= 0) == false {
		return fallback
	} else {
		return s.spawnProtection
	}

}

// hasPhysicsTriggers reports whether the level physics world is available.
func (s *Session) hasPhysicsTriggers() bool {
	return s != nil && s.levelWorld != nil && s.levelWorld.Physics != nil
}

// triggerPointEntities returns entities whose physics trigger volume contains
// the world point.
func (s *Session) triggerPointEntities(point maths.Vec3) map[ecs.EntityID]bool {

	out := make(map[ecs.EntityID]bool)
	if s.hasPhysicsTriggers() == true {

		for _, body_id := range s.levelWorld.Physics.OverlapTriggersPoint(point, physics.LayerTrigger) {

			body := s.levelWorld.Physics.Body(body_id)
			if body == nil || body.Owner == 0 {

				continue
			}

			out[ecs.EntityID(body.Owner)] = true

		}
		return out

	} else {
		return out
	}

}

// triggerCapsuleEntities returns entities whose physics trigger volume
// overlaps the actor capsule.
func (s *Session) triggerCapsuleEntities(actor *Actor) map[ecs.EntityID]bool {

	out := make(map[ecs.EntityID]bool)
	if (actor == nil || s.hasPhysicsTriggers() == false) == false {

		capsule := profileCapsule(actor.Profile(), actor.Position)
		for _, body_id := range s.levelWorld.Physics.OverlapTriggers(capsule, physics.LayerTrigger) {

			body := s.levelWorld.Physics.Body(body_id)
			if body == nil || body.Owner == 0 {

				continue
			}

			out[ecs.EntityID(body.Owner)] = true

		}
		return out

	} else {
		return out
	}

}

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
	} else {

		if a.Kind == KindVorticonGrunt {
			a.AttackCooldown = max(a.AttackCooldown, VorticonAimDelay)
		}
		cmd := botMoveCommand(yaw, s.botNavDirection(a, target, dt))
		if a.Grounded == true && a.leapCooldown <= 0 {

			switch a.Kind {

			case KindVorticonGuard:
				cmd.Jump = distance < 5 && (dy > .65 || distance > 3.8)

			case KindVorticonNinja:
				cmd.Jump = distance > 2.4 && distance < 5.3 && s.hasClearShot(a.Eye(), target.Center(), distance)
				if cmd.Jump == true {
					cmd.Forward, cmd.Strafe = 1, 0
				}

			}
			if cmd.Jump == true {
				a.leapCooldown = 1.6
			}

		}
		return cmd

	}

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
	if distance > reach || s.hasClearShot(origin, point, distance) == false {
		return
	}
	dir := delta.Normalize()
	a.AttackCooldown = delay
	if event == EventShot {

		s.traceHitscan(a, dir, WeaponSpec{Range: reach, Damage: damage, HeadMultiplier: 1})
		return

	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: event, Actor: a.ID, Target: target.ID, Team: a.Team,
		Origin: origin, Direction: dir, Point: point,
	})
	if s.applyDamage(target, a, damage, false, point, dir) > 0 && target.Alive && event == EventVorticonSpit {
		target.burnSource, target.burnTicks, target.burnTimer = a.ID, 4, .45
	}

}

// Burns are authoritative. Only damage and particle events travel over the wire.
func (s *Session) tickBurn(a *Actor, dt float32) {

	source := s.Actor(a.burnSource)
	if a.Alive == false || source == nil {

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

func (s *Session) robotCommand(a *Actor, dt float32) Command {

	if a.RobotState == RobotAim {

		target := s.Actor(a.Focus - 1)
		if target == nil || target.Alive == false || target.Team.Enemy(a.Team) == false {

			s.resetRobotTarget(a)
			return s.robotPatrolCommand(a)

		}
		visible := a.CanSee(target, s.World)
		if visible == true {

			a.RobotLostTimer = 0
			a.RobotLastSeen = target.FocusPoint()

		} else {

			a.RobotLostTimer += dt
			if a.RobotLostTimer >= RobotLostSightTime {

				s.resetRobotTarget(a)
				return s.robotPatrolCommand(a)

			}

		}
		if a.RobotAimTimer > 0 {

			a.RobotAimTimer -= dt
			if a.RobotAimTimer < 0 {
				a.RobotAimTimer = 0
			}

		}
		if visible == true {
			return Command{Yaw: YawFromDirection(target.Position.Sub(a.Position))}
		} else {
			return Command{Yaw: a.Yaw}
		}

	}
	target := s.visibleTarget(a)
	if target != nil {

		// Zero is the unattached sentinel, while player IDs start at zero.
		a.Focus = target.ID + 1
		a.notice(target)
		a.RobotState = RobotAim
		a.RobotAimTimer = RobotAimDelay
		a.RobotLostTimer = 0
		a.RobotLastSeen = target.FocusPoint()
		a.AttackCooldown = 0
		a.burstLeft = 0
		return Command{Yaw: YawFromDirection(target.Position.Sub(a.Position))}

	} else {
		return s.robotPatrolCommand(a)
	}

}

func (s *Session) robotPatrolCommand(a *Actor) Command {

	if marker, ok := s.patrols[a.ID]; ok == true {

		// Track the patrol segment independently of the current aiming yaw.
		target := marker.Position.Add(AimDirection(marker.Yaw, 0).Scale(float32(s.Rules.PatrolDistance)))
		delta := target.Sub(a.Position)
		delta.Y = 0
		if delta.LengthSquared() < .25 {

			marker.Position = target
			marker.Yaw = YawFromDirection(AimDirection(marker.Yaw, 0).Scale(-1))
			s.patrols[a.ID] = marker
			return Command{Yaw: marker.Yaw}

		}
		return Command{Yaw: YawFromDirection(delta), Forward: .65}

	}
	// Alternate between a short patrol and scanning in place.
	phase := (s.time + float32(a.ID)) * 0.25
	if phase-float32(int(phase)) > .7 {
		return Command{Yaw: a.Yaw}
	} else {

		yaw := a.Yaw
		if s.World != nil {
			if _, blocked := s.World.Raycast(maths.NewRay(a.Center(), maths.QFromAxisAngle(maths.V3(0, 1, 0), -yaw).Rotate(maths.V3(0, 0, -1))), 1.15); blocked == true {
				yaw += maths.Pi / 2
			}
		}
		return Command{Yaw: yaw, Forward: .65}

	}

}

func (s *Session) robotReactToHit(target, attacker *Actor, direction maths.Vec3) {

	if target == nil || attacker == nil || target.Kind != KindRobot || target.Alive == false {
		return
	}
	source := maths.V3(-direction.X, 0, -direction.Z)
	if source.LengthSquared() < 1e-6 {

		source = attacker.Position.Sub(target.Position)
		source.Y = 0

	}
	if source.LengthSquared() < 1e-6 {
		return
	}
	target.Yaw = YawFromDirection(source)
	if target.Focus == attacker.ID+1 && target.RobotState == RobotAim {

		target.RobotLostTimer = 0
		target.RobotLastSeen = attacker.FocusPoint()

	} else {
		s.resetRobotTarget(target)
	}

}

func (s *Session) resetRobotTarget(a *Actor) {

	a.notice(nil)
	a.Focus = 0
	a.burstLeft = 0
	a.AttackCooldown = 0
	a.RobotState = RobotPatrol
	a.RobotAimTimer = 0
	a.RobotLostTimer = 0
	a.RobotLastSeen = maths.Vec3{}

}

func (s *Session) visibleTarget(a *Actor) *Actor {

	var best *Actor
	if a.noticed != 0 {
		if target := s.Actor(a.noticed - 1); a.CanSee(target, s.World) == true {
			return target
		}
	}
	nearest := float32(RobotVisionRange)
	for _, other := range s.actorList() {

		if other.Alive == false {
			continue
		}
		dist := a.Eye().Distance(other.FocusPoint())
		if dist <= nearest && a.CanSee(other, s.World) == true {

			best = other
			nearest = dist

		}

	}
	return best

}

func (s *Session) robotAttack(a *Actor) {

	if a.RobotState != RobotAim || a.RobotAimTimer > 0 || a.Focus == 0 || a.AttackCooldown > 0 {
		return
	}
	target := s.Actor(a.Focus - 1)
	if target == nil || target.Alive == false {
		return
	}
	if a.CanSee(target, s.World) == false {
		return
	}
	// Match the offset bore on the right of the turret.
	center := a.Position.Add(maths.V3(0, 1.34, 0))
	offset := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw).Rotate(maths.V3(.405, 0, -.85))
	origin := center.Add(offset)
	point := target.FocusPoint()
	if s.hasClearShot(center, origin, 0) == false || s.hasClearShot(origin, point, 0) == false {
		return
	}
	dir := point.Sub(origin).Normalize()
	s.plasma = append(s.plasma, plasmaBolt{a.ID, origin, dir, PlasmaRange})
	s.events = append(s.events, Event{Type: EventPlasma, Tick: s.tick, Actor: a.ID, Target: target.ID,
		Team: a.Team, Origin: origin, Direction: dir, Point: point})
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
			if hit, ok := s.World.Raycast(maths.NewRay(b.pos, b.dir), step); ok == true {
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

// randomVorticonKind picks uniformly from the four Vorticon variants using the
// session's deterministic RNG.
func (s *Session) randomVorticonKind() ActorKind {

	if s == nil || s.rng == nil {
		return KindVorticonGuard
	} else {
		return ActorKind(KindVorticonGuard + ActorKind(s.rng.Intn(4)))
	}

}

// SetElderConjurer installs the host bridge used for autonomous conjuring.
// Passing nil disables conjuring while leaving all other Elder behavior intact.
func (s *Session) SetElderConjurer(conjurer ElderConjurer) {
	if s != nil {
		s.elderConjurer = conjurer
	}
}

// ElderWaves returns snapshot views of active retaliatory projectiles.
func (s *Session) ElderWaves() []ElderWaveView {

	if s == nil {
		return nil
	}
	out := make([]ElderWaveView, 0, len(s.elderWaves))
	for _, wave := range s.elderWaves {
		out = append(out, ElderWaveView{Owner: wave.owner, Target: wave.target, Position: wave.pos, Direction: wave.dir, Life: wave.life})
	}
	return out

}

func (s *Session) elderByDebt(focus ActorID) *Actor {

	for _, actor := range s.actorList() {
		if actor != nil && actor.Alive && actor.Kind == KindVorticonElder && actor.elderDebt(focus) > 0 {
			return actor
		}
	}
	return nil

}

// elderCommand handles neutral patrol, autonomous conjuring, and retaliation
// against the current debtor. It never calls nearestEnemy and never attacks a
// friendly or unrelated actor.
func (s *Session) elderCommand(a *Actor, dt float32) Command {

	if a != nil && a.Alive == true {

		a.ElderCastCooldown -= dt
		if a.ElderReleaseTimer > 0 {

			a.ElderReleaseTimer -= dt
			debtor_active := a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) > 0
			if debtor_active == false {
				return Command{Yaw: a.Yaw}
			}

		}
		if a.ElderAimTimer > 0 {

			a.ElderAimTimer -= dt
			debtor_active := a.Focus != 0 && a.elderDebt(elderDebtTarget(a.Focus)) > 0
			if debtor_active == false {

				dx, dz := a.ElderAimTarget.X-a.Position.X, a.ElderAimTarget.Z-a.Position.Z
				if dx*dx+dz*dz > 1e-6 {
					a.Yaw = float32(math.Atan2(float64(dx), float64(-dz)))
				}
				// Stand still and hold the kinetic-aim pose toward the pending
				// creation while the shimmer preview fades in.
				return Command{Yaw: a.Yaw}

			}

		}
		if a.ElderCastTimer > 0 {

			a.ElderCastTimer -= dt
			target := s.actorByID(elderDebtTarget(a.Focus))
			if target == nil || target.Alive == false || a.elderDebt(elderDebtTarget(a.Focus)) <= 0 {
				a.ElderCastTimer = 0
			} else if a.ElderCastTimer <= 0 {

				a.ElderCastTimer = 0
				s.spawnElderWave(a, target)
				a.ElderReleaseTimer = .4
				a.ElderCastCooldown = ElderCastCooldown

			}
			return Command{Yaw: a.Yaw}

		}
		target := s.actorByID(elderDebtTarget(a.Focus))
		if a.Focus != 0 && (target == nil || target.Alive == false || a.elderDebt(target.ID) <= 0) {
			// Drop invalid debt and choose the next debtor if one exists.
			a.settleInvalidFocus()
			target = s.actorByID(elderDebtTarget(a.Focus))

		}
		if target != nil {

			delta := target.Position.Sub(a.Position)
			dx, dz := delta.X, delta.Z
			distance := float32(math.Sqrt(float64(dx*dx + dz*dz)))
			target_yaw := float32(math.Atan2(float64(dx), float64(-dz)))
			origin := a.Eye()
			clear := distance <= ElderCastRange && s.hasClearShot(origin, target.Center(), distance)
			if clear == true {

				a.Yaw = target_yaw
				if a.ElderCastCooldown <= 0 {
					// Telegraph first; the visible EventElderCast is emitted when
					// spawnElderWave actually launches the projectile.
					a.ElderCastTimer = ElderCastTelegraph
				}
				return Command{Yaw: target_yaw}

			}
			desired := s.botNavDirection(a, target, dt)
			if desired.LengthSquared() == 0 {
				desired = delta.Normalize()
			}
			cmd := botMoveCommand(target_yaw, desired)
			if a.Grounded && a.leapCooldown <= 0 && (target.Position.Y-a.Position.Y > 0.55 || distance > 2.2) {

				cmd.Jump = true
				a.leapCooldown = 1.25

			}
			return cmd

		}

		// Neutral: move slowly around home and periodically request an item. The
		// request is queued and flushed after the simulation step so the host can
		// install the harness transaction safely.
		a.ElderConjureTimer -= dt
		if a.ElderConjureTimer <= 0 {

			a.ElderConjureTimer = ElderConjureInterval
			if s.elderConjurer != nil {

				item := elderConjureItems[int((uint64(s.tick)+uint64(a.ID)*7)%uint64(len(elderConjureItems)))]
				s.pendingElderConjures = append(s.pendingElderConjures, elderConjureRequest{owner: a.ID, item: item})

			}

		}
		if a.ElderHasGoal == false {

			a.ElderPatrolTimer -= dt
			if a.ElderPatrolTimer <= 0 {

				a.ElderPatrolTimer = 2.4
				to_home := a.ElderHome.Sub(a.Position)
				desired := float32((uint64(s.tick)+uint64(a.ID)*13)%360) * maths.DegToRad
				if to_home.LengthSquared() > 36 {
					desired = float32(math.Atan2(float64(to_home.X), float64(-to_home.Z)))
				}
				if yaw, ok := s.clearElderPatrolYaw(a, desired); ok == true {
					a.ElderPatrolYaw = yaw
				} else {
					a.ElderPatrolTimer = 0.4
				}

			} else if s.elderPatrolClear(a, a.ElderPatrolYaw) == false {
				// A moving obstacle or a newly exposed edge invalidates the corridor
				// before the timer expires. Look for any safe heading immediately.
				if yaw, ok := s.clearElderPatrolYaw(a, a.ElderPatrolYaw+maths.Pi); ok == true {
					a.ElderPatrolYaw = yaw
				}
			}
			if a.Grounded && s.elderPatrolClear(a, a.ElderPatrolYaw) {
				// Patrol speed is intentionally slow. The probe checks ground support
				// ahead of the capsule and two body heights for walls, so the Elder
				// turns around instead of walking off a tile edge.
				a.Yaw = a.ElderPatrolYaw
				return Command{Yaw: a.Yaw, Forward: ElderPatrolSpeed}

			}
			return Command{Yaw: a.ElderPatrolYaw}

		} else {
			return s.elderExpansionCommand(a)
		}

	} else {
		return Command{}
	}

}

// elderPatrolClear reports whether a short step in yaw direction keeps ground
// under the capsule and remains clear of world geometry at knee and chest
// height. It is deterministic and uses only the filtered world collision space.
func (s *Session) elderPatrolClear(a *Actor, yaw float32) bool {

	if a != nil {

		if s.World != nil {

			dir := AimDirection(yaw, 0)
			for _, distance := range []float32{0.55, 0.95} {

				ahead := a.Position.Add(dir.Scale(distance))
				ground_start := ahead.Add(maths.V3(0, 0.45, 0))
				ground, ok := s.World.Raycast(maths.NewRay(ground_start, maths.V3(0, -1, 0)), 1.1)
				if ok == true && absf(ground.Point.Y-a.Position.Y) <= 0.35 {
					for _, height := range []float32{0.45, 1.25} {

						from := a.Position.Add(maths.V3(0, height, 0))
						if _, blocked := s.World.Raycast(maths.NewRay(from, dir), distance-0.05); blocked == true {
							return false
						}

					}
				} else {
					return false
				}

			}
			return true

		} else {
			return true

		}
	} else {
		return false
	}

}

// clearElderPatrolYaw tries a preferred heading, then deterministic turns at
// 45-degree increments, returning the first corridor that stays on ground.
func (s *Session) clearElderPatrolYaw(a *Actor, preferred float32) (float32, bool) {

	if s.elderPatrolClear(a, preferred) == false {

		offsets := []float32{0.25 * maths.Pi, -0.25 * maths.Pi, 0.5 * maths.Pi, -0.5 * maths.Pi, 0.75 * maths.Pi, -0.75 * maths.Pi, maths.Pi, 0.125 * maths.Pi, -0.125 * maths.Pi, 0.375 * maths.Pi, -0.375 * maths.Pi, 0.625 * maths.Pi, -0.625 * maths.Pi, 0.875 * maths.Pi, -0.875 * maths.Pi}
		for _, offset := range offsets {

			candidate := float32(math.Mod(float64(preferred+offset+maths.Pi*4), math.Pi*2) - float64(maths.Pi))
			if s.elderPatrolClear(a, candidate) == true {
				return candidate, true
			}

		}

		return preferred, false

	} else {
		return preferred, true
	}

}

func (s *Session) actorByID(id ActorID) *Actor {

	for _, actor := range s.actorList() {
		if actor.ID == id {
			return actor
		}
	}
	return nil

}

func (s *Session) spawnElderWave(owner, target *Actor) {

	if owner == nil || target == nil || owner.Alive == false || target.Alive == false {
		return
	}
	if owner.elderDebt(target.ID) <= 0 {
		return
	}
	origin := owner.Eye()
	delta := target.Center().Sub(origin)
	if delta.LengthSquared() < 1e-6 {
		return
	}
	dir := delta.Normalize()
	s.elderWaves = append(s.elderWaves, elderWave{
		owner: owner.ID, target: target.ID,
		pos: origin.Add(dir.Scale(0.55)), dir: dir, life: ElderWaveLifetime,
	})
	s.events = append(s.events, Event{Tick: s.tick, Type: EventElderCast, Actor: owner.ID, Target: target.ID, Team: TeamNone, Origin: origin, Point: origin.Add(dir.Scale(0.55)), Direction: dir})

}

// stepElderWaves advances already-launched retaliatory waves. They collide with
// world geometry and only damage the focused debtor. Dodging or spawn
// protection lets a wave pass through without settling debt.
func (s *Session) stepElderWaves(dt float32) {

	if len(s.elderWaves) == 0 {
		return
	}
	kept := s.elderWaves[:0]
	for _, wave := range s.elderWaves {

		owner := s.actorByID(wave.owner)
		target := s.actorByID(wave.target)
		if owner == nil || owner.Alive == false || owner.Kind != KindVorticonElder || owner.elderDebt(wave.target) <= 0 || target == nil || target.Alive == false {
			continue
		}
		wave.life -= dt
		if wave.life <= 0 {
			continue
		}
		step := wave.dir.Scale(ElderWaveSpeed * dt)
		length := step.Length()
		next := wave.pos.Add(step)
		if length > 0 && s.hasClearShot(wave.pos, next, length) == false {

			s.events = append(s.events, Event{Tick: s.tick, Type: EventElderWaveImpact, Actor: wave.owner, Target: wave.target, Team: TeamNone, Point: wave.pos, Direction: wave.dir})
			continue

		}
		wave.pos = next
		center := target.Center()
		radius := profiles[target.Kind].Radius + ElderWaveRadius
		if wave.pos.Sub(center).LengthSquared() <= radius*radius {
			if target.Evading() == false && target.SpawnProtection <= 0 {

				actual := s.applyDamage(target, owner, ElderWaveDamage, false, wave.pos, wave.dir)
				if actual > 0 {

					owner.settleElderDebt(target.ID)
					s.events = append(s.events, Event{Tick: s.tick, Type: EventElderWaveHit, Actor: wave.owner, Target: target.ID, Team: TeamNone, Amount: actual, Point: wave.pos, Direction: wave.dir})
					continue

				}

			}
			// Evaded or temporarily protected: the wave keeps travelling.
		}
		kept = append(kept, wave)

	}
	s.elderWaves = kept

}

// flushElderConjures runs after the simulation scheduler, so installing a
// harness transaction cannot invalidate collections being iterated this tick.
func (s *Session) flushElderConjures() {

	if len(s.pendingElderConjures) == 0 {
		return
	}
	requests := s.pendingElderConjures
	s.pendingElderConjures = nil
	if s.elderConjurer == nil {
		return
	}
	offsets := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}, {2, 0}, {-2, 0}, {0, 2}, {0, -2}}
	for _, request := range requests {

		owner := s.actorByID(request.owner)
		if owner == nil || owner.Alive == false {
			continue
		}
		placed := false
		base_x := math.Round(float64(owner.Position.X))
		base_y := math.Round(float64(owner.Position.Y))
		base_z := math.Round(float64(owner.Position.Z))
		for _, offset := range offsets {
			// The world harness works on the 1 m grid; snap the Elder's
			// continuous movement position before proposing an adjacent cell.
			position := maths.V3(float32(base_x)+float32(offset[0]), float32(base_y), float32(base_z)+float32(offset[1]))
			if s.elderConjurer.ConjureElderItem(owner.ID, request.item, position) == true {

				s.events = append(s.events, Event{Tick: s.tick, Type: EventElderConjure, Actor: owner.ID, Name: request.item, Team: TeamNone, Point: position})
				placed = true
				break

			}

		}
		_ = placed

	}

}

func (s *Session) cancelElderConjures(owner ActorID) {

	if len(s.pendingElderConjures) == 0 {
		return
	}
	kept := s.pendingElderConjures[:0]
	for _, request := range s.pendingElderConjures {
		if request.owner != owner {
			kept = append(kept, request)
		}
	}
	s.pendingElderConjures = kept
	// Persist already-installed waves? Pending waves target this Elder's debt
	// and are removed by the debtor check in stepElderWaves. No overlay rollback
	// occurs here: completed conjures intentionally survive the Elder's death.
}

// SetElderGoal asks one neutral Elder to walk or jump toward a newly created
// expansion target. Combat debts take priority and leave the goal pending.
func (s *Session) SetElderGoal(id ActorID, target maths.Vec3) bool {

	actor := s.actorByID(id)

	if (actor != nil && actor.Alive == true) && actor.Kind == KindVorticonElder {

		actor.ElderGoal = target
		actor.ElderHasGoal = true
		actor.ElderJumpTimer = 0

		return true

	} else {
		return false
	}

}

// ClearElderGoal cancels an expansion target.
func (s *Session) ClearElderGoal(id ActorID) bool {

	actor := s.actorByID(id)

	if actor != nil && actor.Kind == KindVorticonElder {

		actor.ElderHasGoal = false
		actor.ElderJumpTimer = 0

		return true

	} else {
		return false
	}

}

func (s *Session) elderExpansionCommand(a *Actor) Command {

	goal := a.ElderGoal
	dx, dz := goal.X-a.Position.X, goal.Z-a.Position.Z
	horizontal := float32(math.Sqrt(float64(dx*dx + dz*dz)))
	dy := goal.Y - a.Position.Y
	if horizontal < 0.42 && absf(dy) < 0.65 {

		a.ElderHasGoal = false
		a.ElderJumpTimer = 0
		a.ElderHasJumpTarget = false
		return Command{Yaw: a.Yaw}

	}

	if horizontal >= 0.05 {

		yaw := float32(math.Atan2(float64(dx), float64(-dz)))
		if a.Grounded == false {
			// Closed-loop air control steers to the exact jump landing target (the
			// next stair tread or isolated platform), not merely the final goal.
			target := goal
			if a.ElderHasJumpTarget == true {
				target = a.ElderJumpTarget
			}
			to_target := target.Sub(a.Position)
			remaining := float32(math.Sqrt(float64(to_target.X*to_target.X + to_target.Z*to_target.Z)))
			air_yaw := a.Yaw
			if remaining > 0.02 {
				air_yaw = float32(math.Atan2(float64(to_target.X), float64(-to_target.Z)))
			}
			speed := float32(0.9)
			if remaining < 0.35 {
				speed = -0.9
			} else if remaining < 0.75 {
				speed = 0.15
			}
			return Command{Yaw: air_yaw, Forward: speed}

		}
		a.ElderHasJumpTarget = false
		if s.elderPatrolClear(a, yaw) == true {

			speed := float32(0.38)
			if horizontal < 1.2 {
				speed = 0.28
			}
			if a.ElderJumpTimer > 0 {
				a.ElderJumpTimer = 0
			}
			return Command{Yaw: yaw, Forward: speed}

		}
		offsets := []float32{0, 0.2, -0.2, 0.4, -0.4, 0.65, -0.65}
		for _, offset := range offsets {

			candidate := yaw + offset
			if forward, landing, ok := s.elderJumpReach(a, candidate); ok == true {

				a.ElderJumpYaw = candidate
				a.ElderJumpTimer = 0.15
				a.ElderJumpTarget = landing
				a.ElderHasJumpTarget = true
				return Command{Yaw: candidate, Forward: forward, Jump: true}

			}

		}

		return Command{Yaw: yaw}

	} else {
		return Command{Yaw: a.Yaw}
	}

}

// elderJumpReach probes whether a jump in yaw lands on another supported
// surface within non-pogo jump height. It returns the recommended initial
// forward input and the exact landing target used for mid-air steering.
func (s *Session) elderJumpReach(a *Actor, yaw float32) (float32, maths.Vec3, bool) {

	if s.World != nil {

		dir := AimDirection(yaw, 0)
		for _, distance := range []float32{1.0, 1.25, 1.5, 2.0, 2.5, 3.0} {

			landing := a.Position.Add(dir.Scale(distance))
			ray := maths.NewRay(landing.Add(maths.V3(0, 2.2, 0)), maths.V3(0, -1, 0))
			hit, ok := s.World.Raycast(ray, 3.5)
			if ok == false {
				continue
			}
			rise := hit.Point.Y - a.Position.Y
			if rise < -0.3 || rise > 1.15 {
				continue
			}
			if rise > 0.35 && distance > 2.15 {
				// The first stair tread may be two cells away to clear the capsule;
				// later treads are adjacent.
				continue
			}
			clear_height := float32(0.75)
			if rise > 0.35 {
				clear_height = rise + 0.65
			}
			blocked := false
			for _, height := range []float32{clear_height, clear_height + 0.7} {

				from := a.Position.Add(maths.V3(0, height, 0))
				if _, hit_blocked := s.World.Raycast(maths.NewRay(from, dir), distance-0.2); hit_blocked == true {

					blocked = true
					break

				}

			}
			if blocked == true {
				continue
			}
			forward := float32(0.42)
			if rise > 0.35 {

				forward = 0.34
				if distance > 1.1 {
					forward = 0.52
				}
				if distance > 1.8 {
					forward = 0.68
				}

			} else if distance > 2.7 {
				forward = 0.58
			} else if distance > 2.2 {
				forward = 0.50
			}
			target := maths.V3(landing.X, hit.Point.Y, landing.Z)
			return forward, target, true

		}

		return 0, maths.Vec3{}, false

	} else {
		return 0, maths.Vec3{}, false
	}

}

// SetElderAim makes a neutral Elder stand still and aim at target for duration
// seconds while a harness creation shimmer is pending.
func (s *Session) SetElderAim(id ActorID, target maths.Vec3, duration float32) bool {

	actor := s.actorByID(id)

	if ((actor != nil && actor.Alive == true) && actor.Kind == KindVorticonElder) && duration > 0 {

		actor.ElderAimTarget = target
		actor.ElderAimTimer = duration

		return true

	} else {
		return false
	}

}

// StartElderRelease briefly plays the attack/magic-release state after an
// Elder creation commits, replacing the removed dedicated conjure clip.
func (s *Session) StartElderRelease(id ActorID, duration float32) bool {

	actor := s.actorByID(id)

	if ((actor != nil && actor.Alive == true) && actor.Kind == KindVorticonElder) && duration > 0 {

		if duration > actor.ElderReleaseTimer {
			actor.ElderReleaseTimer = duration
		}

		return true

	} else {
		return false
	}

}

func (s *Session) stepFrozen(a *Actor) {

	if a.Effect.Age >= FreezeTimeout {

		s.killHazardActor(a)
		return

	}
	if a.Owner >= 0 {

		buttons := freezeInput(s.commands[a.Owner])
		if a.Effect.Age >= FreezeLock && buttons&^a.freezeButtons != 0 {
			a.Effect.Cracks++
		}
		a.freezeButtons = buttons

	} else if a.Effect.Age >= FreezeLock {
		// Larger enemies break the shell faster.
		interval := .58 - .25*min(1, a.Profile().Radius)
		a.Effect.Cracks = uint8((a.Effect.Age - FreezeLock) / interval)

	}
	if a.Effect.Cracks >= BreakoutPresses {

		a.Effect = ActorEffect{}
		a.thawImmunity = 1.25

	}

}

func (s *Session) contactHazard(a *Actor, hazard *components.HazardVolume) {

	a.Velocity = maths.Vec3{}
	a.Momentum = maths.Vec3{}
	a.SupportVelocity = maths.Vec3{}
	a.Dodge = DodgeState{}
	a.Charge = ChargeNone
	a.ChargeTimer = 0
	a.ChargeHit = false
	a.Reloading = false
	a.ReloadTimer = 0
	a.Focus = 0
	a.path = nil
	switch hazard.Kind {

	case levels.TileWater:
		a.Effect = ActorEffect{Kind: EffectFrozen}
		if a.Owner >= 0 {
			a.freezeButtons = freezeInput(s.commands[a.Owner])
		}
		return

	case levels.TileFire:
		a.Effect = ActorEffect{Kind: EffectBurn}

	case levels.TilePatPat:
		a.Effect = ActorEffect{Kind: EffectBite, TileIndex: hazard.TileIndex}

	}
	s.killHazardActor(a)

}

func (s *Session) killHazardActor(a *Actor) {

	a.Alive = false
	a.Health = 0
	if a.Kind == KindVorticonElder {

		a.clearElderDebts()
		s.cancelElderConjures(a.ID)

	}
	a.RespawnTimer = .75
	if a.Effect.Kind != 0 {
		a.RespawnTimer = a.Profile().RespawnTime
	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: EventHazard, Actor: a.ID, Slot: a.Owner,
		Team: a.Team, Point: a.Position,
	})

}
