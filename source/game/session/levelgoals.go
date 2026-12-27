package session

import (
	"fmt"
	"math"

	"gokeen/engine/ecs"
	maths "gokeen/engine/mathematics"
	"gokeen/game/components"
	"gokeen/levels"
)

type checkpointState struct {
	ID        string
	Position  maths.Vec3
	Yaw       float32
	Health    int
	Magazine  int
	SaveState bool
}

// configureLevelEntities attaches checkpoint and door components to the
// entities created by game/world, then optionally relocates the first human
// slot to an entry spawn entity.
func (s *Session) configureLevelEntities(level *levels.Level, entrySpawn string) error {
	doorEntities := make(map[string]ecs.EntityID)
	for _, e := range level.Entities {
		switch e.Type {
		case "checkpoint":
			props, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
			if err != nil {
				return fmt.Errorf("checkpoint %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			entity_id := s.entityForSource(e.ID)
			if err := s.ecs.Set(entity_id, components.Checkpoint{
				ID:       e.ID,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Volume:   size.Vector(), Radius: radius, SaveState: props.SavesState(),
			}); err != nil {
				return err
			}
		case "exit", "level_exit":
			props, err := levels.DecodeEntityProps[levels.ExitProps](e)
			if err != nil {
				return fmt.Errorf("exit %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			entity_id := s.entityForSource(e.ID)
			door := components.Door{
				ID: e.ID, Kind: components.DoorLevelExit,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
				TargetLevel: props.TargetLevel, Cooldown: 0.5,
			}
			s.copyDoorRuntimeState(entity_id, &door)
			if err := s.ecs.Set(entity_id, door); err != nil {
				return err
			}
			doorEntities[e.ID] = entity_id
		case "sublevel_door":
			props, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
			if err != nil {
				return fmt.Errorf("sublevel door %q: %w", e.ID, err)
			}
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
			if err := s.ecs.Set(entity_id, door); err != nil {
				return err
			}
			doorEntities[e.ID] = entity_id
		case "transport_door":
			props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
			if err != nil {
				return fmt.Errorf("transport door %q: %w", e.ID, err)
			}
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
			if err := s.ecs.Set(entity_id, door); err != nil {
				return err
			}
			doorEntities[e.ID] = entity_id
		}
	}
	// Resolve transport links after all doors exist.
	var linkErr error
	s.ecs.Store[components.Door]().Each(func(entity_id ecs.EntityID, d *components.Door) {
		if linkErr != nil || d.Kind != components.DoorTransport {
			return
		}
		if d.Link != "" {
			target_entity, ok := doorEntities[d.Link]
			if !ok {
				linkErr = fmt.Errorf("transport door %q links to missing door %q", d.ID, d.Link)
				return
			}
			d.DestEntity = target_entity
			target, target_ok := s.ecs.Get[components.Door](target_entity)
			if target_ok == false {
				linkErr = fmt.Errorf("transport door %q links to missing door component %q", d.ID, d.Link)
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
			linkErr = fmt.Errorf("transport door %q has no destination", d.ID)
			return
		}
		if d.Cooldown < 0 {
			d.Cooldown = 0
		}
	})
	if linkErr != nil {
		return linkErr
	}
	if entrySpawn != "" {
		for _, e := range level.Entities {
			if e.ID == entrySpawn {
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

// DoorView is read-only door data used by rendering and LAN clients.
type DoorView struct {
	ID       string
	Position maths.Vec3
	Yaw      float32
	Volume   maths.Vec3
	Radius   float32
	Link     string
	DestPos  *maths.Vec3
	DestYaw  float32
}

// Doors returns read-only transport/exit door state.
func (s *Session) Doors() []DoorView {
	out := make([]DoorView, 0)
	if s == nil || s.ecs == nil {
		return out
	}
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
		})
	})
	return out
}

// TakeTransition returns and clears any pending level transition.
func (s *Session) TakeTransition() *Transition {
	if s.pendingTransit == nil {
		return nil
	}
	t := *s.pendingTransit
	s.pendingTransit = nil
	return &t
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
		if !a.Alive || a.Kind != KindKeen || a.Owner < 0 {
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
			} else if !insideVolume(a.Position, cp.Position, cp.Volume, cp.Radius) {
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
				inside = insideDoorTrigger(a.Position, d)
			} else if has_physics == true {
				inside = point_hits[entity_id]
			} else {
				inside = insideVolume(a.Position, d.Position, d.Volume, d.Radius)
			}
			if d.Inside == nil {
				d.Inside = make(map[uint32]bool)
			}
			was := d.Inside[uint32(a.ID)]
			d.Inside[uint32(a.ID)] = inside
			if !inside || was {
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
				outDir := TransformPortalDirection(AimDirection(a.Yaw, 0), d.Yaw, d.DestYaw)
				if outDir.LengthSquared() < 1e-8 {
					outDir = AimDirection(d.DestYaw, 0)
				}
				a.Yaw = YawFromDirection(outDir)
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
			if !inside || was || sw.CooldownTimer > 0 || (sw.Once && sw.Activated) {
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

// TransformPortalDirection maps a direction in source-portal space into the
// destination exit-gateway frame. The source and exit right/forward axes
// invert while up stays up, which maps a straight entry (-sourceNormal) to a
// straight exit (+exitForward) and preserves diagonal angles.
func TransformPortalDirection(v maths.Vec3, srcYaw, dstYaw float32) maths.Vec3 {
	sr := maths.V3(float32(math.Cos(float64(srcYaw))), 0, float32(math.Sin(float64(srcYaw))))
	sf := maths.V3(float32(math.Sin(float64(srcYaw))), 0, -float32(math.Cos(float64(srcYaw))))
	dr := maths.V3(float32(math.Cos(float64(dstYaw))), 0, float32(math.Sin(float64(dstYaw))))
	df := maths.V3(float32(math.Sin(float64(dstYaw))), 0, -float32(math.Cos(float64(dstYaw))))
	x := v.Dot(sr)
	z := v.Dot(sf)
	return dr.Scale(-x).Add(maths.V3(0, v.Y, 0)).Add(df.Scale(-z))
}

// insideDoorTrigger treats portal doors as aperture planes rather than solid
// trigger boxes: an actor teleports when crossing the door plane inside the
// opening, not when first touching the trigger's outer boundary.
func insideDoorTrigger(pos maths.Vec3, d *components.Door) bool {
	if d.Kind != components.DoorTransport || d.Radius > 0 || d.Volume.X <= 0 || d.Volume.Y <= 0 {
		return insideVolume(pos, d.Position, d.Volume, d.Radius)
	}
	forward := maths.V3(float32(math.Sin(float64(d.Yaw))), 0, -float32(math.Cos(float64(d.Yaw))))
	right := maths.V3(float32(math.Cos(float64(d.Yaw))), 0, float32(math.Sin(float64(d.Yaw))))
	rel := pos.Sub(d.Position)
	along := rel.Dot(forward)
	lateral := rel.Dot(right)
	if math.Abs(float64(along)) > 0.4 {
		return false
	}
	if math.Abs(float64(lateral)) > float64(d.Volume.X*0.5) {
		return false
	}
	bottom := d.Position.Y - d.Volume.Y*0.5
	top := d.Position.Y + d.Volume.Y*0.5
	return pos.Y >= bottom-0.2 && pos.Y <= top
}

func insideVolume(pos, center, size maths.Vec3, radius float32) bool {
	if radius > 0 {
		return pos.Sub(center).Length() <= radius
	}
	if size.X <= 0 && size.Y <= 0 && size.Z <= 0 {
		return false
	}
	a := pos.X - center.X
	b := pos.Y - center.Y
	c := pos.Z - center.Z
	return a >= -size.X*0.5 && a <= size.X*0.5 &&
		b >= -size.Y*0.5 && b <= size.Y*0.5 &&
		c >= -size.Z*0.5 && c <= size.Z*0.5
}
