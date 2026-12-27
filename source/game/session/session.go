package session

import (
	"errors"
	"fmt"
	"math"

	"gokeen/engine/camera"
	"gokeen/engine/ecs"
	"gokeen/engine/mathematics"
	"gokeen/engine/physics"
	"gokeen/engine/script"
	"gokeen/game/components"
	"gokeen/game/modes"
	"gokeen/game/world"
	"gokeen/levels"
)

// SpawnMarker is a named location where a particular kind of actor can enter
// the match. Arena levels provide these as entities.
type SpawnMarker struct {
	Kind     ActorKind
	Position maths.Vec3
	Yaw      float32
	// Slot is 1..4 for explicit co-op spawn assignment; zero keeps list order.
	Slot int
}

type Session struct {
	LevelID         levels.LevelID
	Rules           levels.Rules
	Mode            levels.Mode
	World           physics.Space
	Config          Config
	friendlyFire    bool
	spawnProtection float32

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
	scheduler         *ecs.Scheduler
	tickState         tickState
}

// NewFromLevel builds a session from a validated level. Spawn markers are
// read from entities named keen_spawn, yorp_spawn, garg_spawn, and vorticon_spawn.
func NewFromLevel(level *levels.Level, physical_world *physics.Mesh, cfg Config) (*Session, error) {
	if level == nil {
		return nil, errors.New("nil level")
	}
	if level.Rules == nil {
		return nil, fmt.Errorf("level %q has no explicit rules", level.ID)
	}
	mode := level.EffectiveMode()
	descriptor, has_mode := modes.BuiltinRegistry().Get(mode)
	if has_mode == false {
		return nil, fmt.Errorf("level %q has unsupported mode %q", level.ID, mode)
	}
	if len(cfg.Players) > 0 {
		if err := descriptor.ValidatePlayerCount(len(cfg.Players)); err != nil {
			return nil, err
		}
		if mode != levels.ModeArena {
			for i, player := range cfg.Players {
				if player.Team == TeamAlien {
					return nil, fmt.Errorf("player %d: team alien is only supported in arena mode", i)
				}
			}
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
			if perr != nil {
				return nil, fmt.Errorf("keen_spawn %q: %w", e.ID, perr)
			}
			slot = props.Slot
		case "yorp_spawn":
			kind = KindYorp
		case "garg_spawn":
			kind = KindGarg
		case "vorticon_spawn":
			kind = KindVorticon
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
	s, err := New(cfg, physical_world, *level.Rules, level.Spawn.Position.Vector(), markers)
	if err != nil {
		return nil, err
	}
	s.LevelID = level.ID
	s.Mode = mode
	if level.Rules.SharedCheckpoints != nil {
		s.sharedCheckpoints = level.Rules.SharedCheckpointsEnabled()
	} else {
		s.sharedCheckpoints = modes.BuiltinRegistry().Resolve(mode).SharedCheckpoints
	}
	built, buildErr := world.BuildEntities(level, physics.NewWorld(physical_world))
	if buildErr != nil {
		return nil, buildErr
	}
	s.attachLevelWorld(built)
	s.World = built.Physics.FilteredSpace(physics.LayerWorld | physics.LayerKinematic)
	if err := s.configureLevelEntities(level, cfg.EntrySpawn); err != nil {
		return nil, err
	}
	if err := s.configureKeenMechanics(level); err != nil {
		return nil, err
	}
	for _, objective := range level.Objectives {
		s.DefineObjective(objective.ID, objective.Description, objective.Shared)
	}
	return s, nil
}

// New creates a session with all human slots and bots already spawned.
func New(cfg Config, world *physics.Mesh, rules levels.Rules, fallbackSpawn maths.Vec3, markers []SpawnMarker) (*Session, error) {
	for i := range cfg.Players {
		if cfg.Players[i].Team == TeamNone {
			cfg.Players[i].Team = TeamKeen
		}
		if cfg.Players[i].Team != TeamKeen && cfg.Players[i].Team != TeamAlien {
			return nil, fmt.Errorf("player %d: unsupported team %q", i, cfg.Players[i].Team)
		}
		if cfg.Players[i].Name == "" {
			cfg.Players[i].Name = fmt.Sprintf("Keen %d", i+1)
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
	}
	if rules.SpawnProtection != nil {

		s.spawnProtection = rules.SpawnProtectionDuration(0)
	}
	for _, m := range markers {
		s.addSpawnMarkerEntity(m)
	}
	if len(s.spawnMarkersFor(KindKeen)) == 0 {
		s.addSpawnMarkerEntity(SpawnMarker{Kind: KindKeen, Position: fallbackSpawn})
	}
	nav_grids := make(sessionNavGrids)
	if cfg.YorpCount > 0 || cfg.GargCount > 0 || cfg.VorticonCount > 0 {
		for _, kind := range []ActorKind{KindYorp, KindGarg, KindVorticon} {
			p := profiles[kind]
			nav_grids[kind] = buildNavGrid(world, p)
		}
	}
	s.ecs.SetResource(nav_grids)
	s.ecs.SetResource(sessionBotCursor{values: make(map[ActorKind]int)})
	for slot, pc := range cfg.Players {
		marker := s.chooseSpawnMarker(KindKeen, pc.Team, slot, nil)
		a := s.spawnActor(KindKeen, pc.Team, slot, pc.Name, marker.Position, true)
		a.Yaw = marker.Yaw
	}
	for i := 0; i < cfg.YorpCount; i++ {
		marker := s.chooseSpawnMarker(KindYorp, TeamAlien, -1, nil)
		a := s.spawnActor(KindYorp, TeamAlien, -1, "Yorp", marker.Position, true)
		a.Yaw = marker.Yaw
	}
	for i := 0; i < cfg.GargCount; i++ {
		marker := s.chooseSpawnMarker(KindGarg, TeamAlien, -1, nil)
		a := s.spawnActor(KindGarg, TeamAlien, -1, "Garg", marker.Position, true)
		a.Yaw = marker.Yaw
	}
	for i := 0; i < cfg.VorticonCount; i++ {
		marker := s.chooseSpawnMarker(KindVorticon, TeamAlien, -1, nil)
		a := s.spawnActor(KindVorticon, TeamAlien, -1, "Vorticon", marker.Position, true)
		a.Yaw = marker.Yaw
	}
	s.initSystems()
	return s, nil
}

func (s *Session) spawnActor(kind ActorKind, team Team, owner int, name string, pos maths.Vec3, initial bool) *Actor {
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
		a.SpawnProtection = s.spawnProtectionFor(1.5)
		a.Yaw = 0
	} else {
		a.SpawnProtection = s.spawnProtectionFor(1.0)
		a.Yaw = float32(math.Pi)
		a.VoiceCooldown = 2.5 + float32((uint32(a.ID)*37)%45)/10
	}
	s.attachActorEntity(a)
	evType := EventSpawn
	if !initial {
		evType = EventRespawn
	}
	s.events = append(s.events, Event{
		Tick: s.tick, Type: evType, Actor: a.ID, Slot: owner, Team: team,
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
		if len(list) == 0 {
			return SpawnMarker{Kind: KindKeen}
		}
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
	}
	if len(list) == 0 {
		// Fall back to the far end of the Keen spawn list or the level spawn.
		keens := s.spawnMarkersFor(KindKeen)
		if len(keens) > 0 {
			return keens[len(keens)-1]
		}
		return SpawnMarker{Kind: kind}
	}
	if len(list) == 1 {
		return list[0]
	}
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
			if !a.Alive || a.Team != team.EnemyTeam() || a == exclude {
				continue
			}
			if candidate.Position.Sub(a.Position).Length() < safe_radius {
				too_close = true
				break
			}
		}
		if too_close {
			continue
		}
		cursor.values[kind] = idx + 1
		return candidate
	}
	cursor.values[kind] = start + 1
	return list[start]
}
func (t Team) EnemyTeam() Team {
	if t == TeamKeen {
		return TeamAlien
	}
	if t == TeamAlien {
		return TeamKeen
	}
	return TeamNone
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
func (s *Session) Tick() uint64  { return s.tick }
func (s *Session) Time() float32 { return s.time }
func (s *Session) Winner() Team  { return s.winner }
func (s *Session) Score(team Team) int {
	if int(team) >= len(s.score) {
		return 0
	}
	return s.score[team]
}

func (s *Session) Snapshot() Snapshot {
	snap := Snapshot{Tick: s.tick, Time: s.time, Score: s.score, Winner: s.winner, Elevators: s.Elevators()}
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
	if dt <= 0 {
		return nil
	}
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
	s.tick++
	s.time += dt
	return append([]Event(nil), s.events...)
}

// AddSystem appends an additional deterministic system to the session
// scheduler. Systems run in ascending Order after the built-in phases.
func (s *Session) AddSystem(system ecs.System) {
	if s == nil || system == nil || s.scheduler == nil {

		return
	}

	s.scheduler.Add(system)
}

func (s *Session) moveActor(a *Actor, cmd Command, dt float32, poleActive bool) bool {
	forward := maths.V3(float32(math.Sin(float64(cmd.Yaw))), 0, -float32(math.Cos(float64(cmd.Yaw)))).Normalize()
	right := forward.Cross(maths.V3(0, 1, 0)).Normalize()
	wish := forward.Scale(cmd.Forward).Add(right.Scale(cmd.Strafe))
	if wish.LengthSquared() > 1 {
		wish = wish.Normalize()
	}
	charging := a.Kind == KindGarg && a.Charge == ChargeDashing
	prevY := a.Position.Y
	blocked := stepActorMovementMode(s.World, a, wish, cmd.Jump, charging, dt, cmd.Climb, poleActive)
	s.applyElevatorSupport(a, prevY)
	return blocked
}

// stepActorMovement is the shared movement kernel used by the authoritative
// session and the client-side local predictor. wish is already expressed as a
// world-space horizontal direction with length <= 1.
func stepActorMovement(world physics.Space, a *Actor, wish maths.Vec3, jump, charging bool, dt float32) bool {
	return stepActorMovementMode(world, a, wish, jump, charging, dt, 0, false)
}

func stepActorMovementMode(world physics.Space, a *Actor, wish maths.Vec3, jump, charging bool, dt, climb float32, poleActive bool) bool {
	p := profiles[a.Kind]
	if charging {
		a.Velocity.X = a.ChargeDir.X * GargChargeSpeed
		a.Velocity.Z = a.ChargeDir.Z * GargChargeSpeed
	} else {
		control := float32(1)
		if !a.Grounded {
			control = p.AirControl
		}
		target := wish.Scale(p.MoveSpeed)
		deltaV := target.Sub(maths.V3(a.Velocity.X, 0, a.Velocity.Z))
		maxDelta := p.Acceleration * control * dt
		if deltaV.Length() > maxDelta && maxDelta > 0 {
			deltaV = deltaV.Normalize().Scale(maxDelta)
		}
		a.Velocity.X += deltaV.X
		a.Velocity.Z += deltaV.Z
		if wish.LengthSquared() == 0 && a.Grounded {
			friction := float32(math.Pow(0.0005, float64(dt)))
			if a.Charge == ChargeWindup || a.Charge == ChargeRecover {
				friction = float32(math.Pow(0.0000001, float64(dt)))
			}
			a.Velocity.X *= friction
			a.Velocity.Z *= friction
		}
	}
	if poleActive {
		if climb > 1 {
			climb = 1
		}
		if climb < -1 {
			climb = -1
		}
		a.Velocity.Y = climb * PoleClimbSpeed
		if climb == 0 {
			a.Velocity.Y = 0
		}
	} else {
		a.Velocity.Y -= p.Gravity * dt
		if a.Grounded && jump && p.JumpSpeed > 0 && !charging {
			// Leaving a moving platform inherits its full velocity vector.
			if a.SupportVelocity.LengthSquared() > 0 {
				a.Momentum = a.Momentum.Add(a.SupportVelocity)
				a.SupportVelocity = maths.Vec3{}
				a.momentumClamp()
			}
			a.Velocity.Y = p.JumpSpeed
			a.Grounded = false
		}
	}
	// Inherited momentum decays gradually instead of being overwritten by
	// movement control, so elevator launches stay physical but controllable.
	if p.AirDrag > 0 || p.GroundFriction > 0 {
		if a.Grounded {
			speed := a.Momentum.Length()
			if speed > 0 {
				next := speed - p.GroundFriction*dt
				if next <= 0 {
					a.Momentum = maths.Vec3{}
				} else {
					a.Momentum = a.Momentum.Scale(next / speed)
				}
			}
			// Preserve previously accumulated horizontal speed while grounded
			// so the friction above is the single throttle.
		} else if p.AirDrag > 0 && a.Momentum.LengthSquared() > 0 {
			a.Momentum = a.Momentum.Scale(float32(math.Exp(-float64(p.AirDrag * dt))))
		}
	}
	totalMove := a.Velocity.Add(a.Momentum).Scale(dt)
	capsule := profileCapsule(p, a.Position)
	collided := false
	if world != nil {
		before := capsule.A
		capsule, collided = world.MoveCapsule(capsule, totalMove)
		if collided {
			// Cancel momentum into a blocked direction using the actual
			// displacement so wall impacts do not keep stale velocity.
			actual := capsule.A.Sub(before)
			if dt > 0 {
				actual = actual.Scale(1 / dt)
			}
			ex := actual.X - a.Velocity.X
			ez := actual.Z - a.Velocity.Z
			if (totalMove.X > 0 && actual.X < totalMove.X-0.001) || (totalMove.X < 0 && actual.X > totalMove.X+0.001) {
				a.Velocity.X, a.Momentum.X = 0, 0
				_ = ex
			}
			if (totalMove.Z > 0 && actual.Z < totalMove.Z-0.001) || (totalMove.Z < 0 && actual.Z > totalMove.Z+0.001) {
				a.Velocity.Z, a.Momentum.Z = 0, 0
				_ = ez
			}
			if totalMove.Y > 0 && actual.Y < totalMove.Y-0.001 {
				a.Velocity.Y, a.Momentum.Y = 0, 0
			}
		}
	} else {
		capsule = capsule.Translated(totalMove)
	}
	a.Position = capsule.A.Sub(maths.V3(0, p.Radius, 0))
	a.Grounded = groundCheckWorld(world, a, capsule, p)
	if poleActive && climb > 0 {
		a.Grounded = false
	}
	if a.Grounded && a.Velocity.Y <= 0 {
		a.Velocity.Y = 0
		if a.Momentum.Y < 0 {
			a.Momentum.Y = 0
		}
	}
	return collided && charging && chargeBlockedByStaticWorld(world, a, p, dt)
}

// chargeBlockedByStaticWorld distinguishes a wall stop from floor/ramp contact
// by probing slightly ahead of the capsule along the charge direction.
func chargeBlockedByStaticWorld(world physics.Space, a *Actor, p Profile, dt float32) bool {
	if world == nil {
		return false
	}
	probe := profileCapsule(p, a.Position.Add(a.ChargeDir.Scale(GargChargeSpeed*dt*1.5)))
	contacts := world.CapsuleContacts(probe)
	for _, c := range contacts {
		if c.Normal.Y < 0.6 && c.Normal.Dot(a.ChargeDir) < -0.3 {
			return true
		}
	}
	return false
}

func groundCheckWorld(world physics.Space, a *Actor, capsule physics.Capsule, p Profile) bool {
	if world == nil || a.Velocity.Y > 0.1 {
		return false
	}
	origin := capsule.A.Add(mathsV3(0, 0.05, 0))
	hit, ok := world.Raycast(maths.NewRay(origin, mathsV3(0, -1, 0)), p.Radius+0.3)
	return ok && hit.Normal.Y > 0.5
}

// Predictor runs the same movement kernel locally for a client's own Keen so
// input feels immediate between server snapshots. It intentionally ignores
// remote actors and weapon simulation; those remain host-authoritative.
type Predictor struct {
	World     *physics.Mesh
	Actor     Actor
	Elevators []ElevatorView

	physicsWorld   *physics.World
	moveSpace      physics.Space
	elevatorBodies map[string]physics.BodyID
}

func NewPredictor(world *physics.Mesh, initial Actor) *Predictor {
	physics_world := physics.NewWorld(world)
	return &Predictor{
		World:          world,
		Actor:          initial,
		physicsWorld:   physics_world,
		moveSpace:      physics_world.FilteredSpace(physics.LayerWorld | physics.LayerKinematic),
		elevatorBodies: make(map[string]physics.BodyID),
	}
}

// SetElevators refreshes the replicated moving-platform state used by local
// prediction. The predictor advances them with their authoritative velocity
// between snapshots.
func (p *Predictor) SetElevators(elevators []ElevatorView) {
	if p == nil {
		return
	}
	p.Elevators = append(p.Elevators[:0], elevators...)
	if p.physicsWorld == nil {
		p.physicsWorld = physics.NewWorld(p.World)
		p.moveSpace = p.physicsWorld.FilteredSpace(physics.LayerWorld | physics.LayerKinematic)
		p.elevatorBodies = make(map[string]physics.BodyID)
	}
	active := make(map[string]bool, len(p.Elevators))
	for i := range p.Elevators {
		e := &p.Elevators[i]
		active[e.ID] = true
		if body_id, ok := p.elevatorBodies[e.ID]; ok == true {
			p.physicsWorld.SetBodyPosition(body_id, e.Point)
			if body := p.physicsWorld.Body(body_id); body != nil {
				body.Velocity = e.Velocity
			}
			continue
		}
		size := e.Size
		if size.LengthSquared() < 1e-6 {
			size = maths.V3(2, 1, 2)
		}
		p.elevatorBodies[e.ID] = p.physicsWorld.AddBody(physics.Body{
			Motion: physics.MotionKinematic, Shape: physics.ShapeBox,
			Position: e.Point, HalfExtents: size.Scale(0.5),
			Layer: physics.LayerKinematic, Mask: physics.LayerWorld | physics.LayerActor,
		})
	}
	for id, body_id := range p.elevatorBodies {
		if active[id] == false {
			p.physicsWorld.RemoveBody(body_id)
			delete(p.elevatorBodies, id)
		}
	}
}

func (p *Predictor) Step(cmd Command, dt float32) {
	if p == nil || dt <= 0 || !p.Actor.Alive {
		return
	}
	p.Actor.Yaw = cmd.Yaw
	p.Actor.Pitch = cmd.Pitch
	forward := maths.V3(float32(math.Sin(float64(cmd.Yaw))), 0, -float32(math.Cos(float64(cmd.Yaw)))).Normalize()
	right := forward.Cross(maths.V3(0, 1, 0)).Normalize()
	wish := forward.Scale(cmd.Forward).Add(right.Scale(cmd.Strafe))
	if wish.LengthSquared() > 1 {
		wish = wish.Normalize()
	}
	profile := p.Actor.Profile()
	oldSupport := p.Actor.SupportVelocity
	p.Actor.SupportVelocity = maths.Vec3{}
	var supported *ElevatorView
	for i := range p.Elevators {
		e := &p.Elevators[i]
		old := e.Point
		if e.State != 0 {
			e.Point = e.Point.Add(e.Velocity.Scale(dt))
		}
		if body_id, ok := p.elevatorBodies[e.ID]; ok == true {
			p.physicsWorld.SetBodyPosition(body_id, e.Point)
		}
		oldTop := old.Y + e.Size.Y*0.5
		footInside := math.Abs(float64(p.Actor.Position.X-e.Point.X)) <= float64(e.Size.X*0.5+0.25) &&
			math.Abs(float64(p.Actor.Position.Z-e.Point.Z)) <= float64(e.Size.Z*0.5+0.25)
		if footInside && p.Actor.Grounded && math.Abs(float64(p.Actor.Position.Y-oldTop)) <= 0.25 {
			p.Actor.Position = p.Actor.Position.Add(e.Point.Sub(old))
			supported = e
		}
	}
	if supported != nil {
		p.Actor.SupportVelocity = supported.Velocity
	} else if p.Actor.Grounded && oldSupport.LengthSquared() > 0 {
		p.Actor.Momentum = p.Actor.Momentum.Add(oldSupport)
		p.Actor.momentumClamp()
	}
	move_space := p.moveSpace
	if move_space == nil {
		move_space = p.World
	}
	stepActorMovement(move_space, &p.Actor, wish, cmd.Jump, false, dt)
	if p.Actor.Velocity.Y > 0 {
		p.Actor.SupportVelocity = maths.Vec3{}
		return
	}
	for i := range p.Elevators {
		e := &p.Elevators[i]
		top := e.Point.Y + e.Size.Y*0.5
		if math.Abs(float64(p.Actor.Position.X-e.Point.X)) > float64(e.Size.X*0.5+0.25) ||
			math.Abs(float64(p.Actor.Position.Z-e.Point.Z)) > float64(e.Size.Z*0.5+0.25) {
			continue
		}
		if p.Actor.Position.Y <= top+0.16 && p.Actor.Position.Y >= top-0.55 && p.Actor.Velocity.Y+p.Actor.Momentum.Y <= 0.5 {
			p.Actor.Position.Y = top
			p.Actor.Velocity.Y = 0
			p.Actor.Momentum.Y = 0
			p.Actor.Grounded = true
			p.Actor.SupportVelocity = e.Velocity
			_ = profile
			break
		}
	}
}

// Reconcile replaces the predicted state with an authoritative snapshot
// before pending, unacknowledged inputs are replayed.
func (p *Predictor) Reconcile(authoritative Actor) {
	if p == nil {
		return
	}
	p.Actor = authoritative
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
			if body != nil {
				actor.Position = body.Position
			}
		}
		return
	}
	alive := make([]int, 0, len(actors))
	for i, a := range actors {
		if a.Alive {
			alive = append(alive, i)
		}
	}
	for iter := 0; iter < 3; iter++ {
		anyPushed := false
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
				minDist := pa.Radius + pb.Radius
				distSq := dx*dx + dz*dz
				if distSq >= minDist*minDist {
					continue
				}
				var nx, nz float32
				dist := float32(math.Sqrt(float64(distSq)))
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
				pen := minDist - dist
				invA, invB := 1/pa.Mass, 1/pb.Mass
				total := invA + invB
				if total <= 0 {
					continue
				}
				moveA := pen * (invA / total)
				moveB := pen * (invB / total)
				a.Position.X += nx * moveA
				a.Position.Z += nz * moveA
				b.Position.X -= nx * moveB
				b.Position.Z -= nz * moveB
				anyPushed = true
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
			if hit {
				a.Position = capsule.A.Sub(mathsV3(0, p.Radius, 0))
			}
		}
		if !anyPushed {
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
