package session

import "fmt"
import "gokeen/engine/camera"
import "gokeen/engine/ecs"
import "gokeen/engine/scene"
import "gokeen/engine/script"
import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "gokeen/game/world"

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
			if built.Builder == nil {

				return 0, false
			}
			return built.Builder.ResolveID(source_id)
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
					if built.Builder == nil {

						return 0, nil
					}
					created, err := built.Builder.Spawn(request.Prefab, scene.Placement{
						ID: request.ID, Prefab: request.Prefab,
						Transform: request.Transform, Properties: request.Properties,
					})
					if err != nil || len(created) == 0 {

						return 0, err
					}
					_ = world.Set(created[0], components.Spawned{
						Prefab: request.Prefab, Properties: append([]byte(nil), request.RawProperties...),
					})
					return created[0], nil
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
	if actor == nil {

		return 0
	}

	if s.ecs == nil {

		s.ecs = ecs.NewWorld()
	}

	if s.actorEntities == nil {

		s.actorEntities = make(map[ActorID]ecs.EntityID)
	}

	if existing, ok := s.actorEntities[actor.ID]; ok == true {

		return existing
	}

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

// actorTransform converts an actor's feet position and yaw into a transform.
func actorTransform(actor *Actor) maths.Transform {
	return maths.Transform{
		Position: actor.Position,
		Rotation: maths.QFromAxisAngle(maths.V3(0, 1, 0), -actor.Yaw),
		Scale:    maths.V3(1, 1, 1),
	}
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
	if s == nil || s.ecs == nil {

		return nil
	}

	actor, ok := s.ecs.Get[*Actor](entity_id)
	if ok == false {

		return nil
	}

	return *actor
}

// TakeCameraRequests returns and clears camera requests emitted by scripts.
func (s *Session) TakeCameraRequests() []camera.Request {
	if s == nil || len(s.cameraRequests) == 0 {

		return nil
	}

	out := append([]camera.Request(nil), s.cameraRequests...)
	s.cameraRequests = s.cameraRequests[:0]
	return out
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
	if s == nil || len(s.scriptEmitted) == 0 {

		return nil
	}

	out := append([]script.Emitted(nil), s.scriptEmitted...)
	s.scriptEmitted = s.scriptEmitted[:0]
	return out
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
	if s == nil || s.ecs == nil {

		return nil
	}

	stored := s.ecs.Store[*Actor]().Values()
	out := make([]*Actor, 0, len(stored))
	for _, value := range stored {
		if value != nil && *value != nil {

			out = append(out, *value)
		}
	}
	return out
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

// spawnKindForActor maps actor kinds to prefab spawn kind strings.
func spawnKindForActor(kind ActorKind) string {
	switch kind {
	case KindKeen:
		return "keen_spawn"
	case KindYorp:
		return "yorp_spawn"
	case KindGarg:
		return "garg_spawn"
	case KindVorticon:
		return "vorticon_spawn"
	default:
		return ""
	}
}

// spawnMarkersFor returns all ECS spawn markers compatible with kind.
func (s *Session) spawnMarkersFor(kind ActorKind) []SpawnMarker {
	if s == nil || s.ecs == nil {

		return nil
	}

	var out []SpawnMarker
	s.ecs.Store[components.SpawnPoint]().Each(func(entity_id ecs.EntityID, point *components.SpawnPoint) {
		if spawnPointMatches(point.Kind, kind) == false {

			return
		}

		position := maths.Vec3{}
		if transform, ok := s.ecs.Get[components.Transform](entity_id); ok == true {

			position = transform.Value.Position
		}

		out = append(out, SpawnMarker{
			Kind: kind, Position: position, Yaw: point.Yaw, Slot: point.Slot,
		})
	})
	return out
}

// spawnPointMatches recognizes both authored element names (keen_spawn) and
// legacy placement kinds (yorp).
func spawnPointMatches(point_kind string, actor_kind ActorKind) bool {
	switch actor_kind {
	case KindKeen:
		return point_kind == "keen_spawn" || point_kind == "keen"
	case KindYorp:
		return point_kind == "yorp_spawn" || point_kind == "yorp"
	case KindGarg:
		return point_kind == "garg_spawn" || point_kind == "garg"
	case KindVorticon:
		return point_kind == "vorticon_spawn" || point_kind == "vorticon"
	default:
		return false
	}
}

type sessionNavGrids map[ActorKind]*navGrid

type sessionBotCursor struct {
	values map[ActorKind]int
}

// navGridFor returns the derived navigation grid resource for kind.
func (s *Session) navGridFor(kind ActorKind) *navGrid {
	if s == nil || s.ecs == nil {

		return nil
	}

	grids, ok := s.ecs.Resource[sessionNavGrids]()
	if ok == false || grids == nil {

		return nil
	}

	return (*grids)[kind]
}
