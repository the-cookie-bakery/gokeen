package session

import (
	"fmt"

	maths "gokeen/engine/mathematics"
	"gokeen/levels"
)

type checkpointDef struct {
	ID        string
	Position  maths.Vec3
	Volume    maths.Vec3 // full box size, or zero when Radius > 0
	Radius    float32
	SaveState bool
}

type checkpointState struct {
	ID        string
	Position  maths.Vec3
	Yaw       float32
	Health    int
	Magazine  int
	SaveState bool
}

type doorKind uint8

const (
	doorLevelExit doorKind = iota + 1
	doorSublevel
	doorTransport
)

type doorDef struct {
	ID          string
	Kind        doorKind
	Position    maths.Vec3
	Yaw         float32
	Volume      maths.Vec3
	Radius      float32
	TargetLevel string
	TargetSpawn string
	ReturnSpawn string
	Link        string
	DestPos     *maths.Vec3
	DestYaw     float32
	DestIndex   int
	Cooldown    float32
}

// configureLevelEntities parses checkpoint and door entities from the level
// and optionally relocates the first human slot to an entry spawn entity.
func (s *Session) configureLevelEntities(level *levels.Level, entrySpawn string) error {
	doorIndex := make(map[string]int)
	for _, e := range level.Entities {
		switch e.Type {
		case "checkpoint":
			props, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
			if err != nil {
				return fmt.Errorf("checkpoint %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			s.checkpoints = append(s.checkpoints, checkpointDef{
				ID:       e.ID,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Volume:   size.Vector(), Radius: radius, SaveState: props.SavesState(),
			})
		case "exit", "level_exit":
			props, err := levels.DecodeEntityProps[levels.ExitProps](e)
			if err != nil {
				return fmt.Errorf("exit %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			s.doors = append(s.doors, doorDef{
				ID: e.ID, Kind: doorLevelExit,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
				TargetLevel: props.TargetLevel, Cooldown: 0.5,
			})
			doorIndex[e.ID] = len(s.doors) - 1
		case "sublevel_door":
			props, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
			if err != nil {
				return fmt.Errorf("sublevel door %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			s.doors = append(s.doors, doorDef{
				ID: e.ID, Kind: doorSublevel,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
				TargetLevel: props.TargetLevel, TargetSpawn: props.TargetSpawn,
				ReturnSpawn: props.ReturnSpawn, Cooldown: 0.5,
			})
			doorIndex[e.ID] = len(s.doors) - 1
		case "transport_door":
			props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
			if err != nil {
				return fmt.Errorf("transport door %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 3, 2})
			d := doorDef{
				ID: e.ID, Kind: doorTransport,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Yaw:      e.Transform.Rotation[1] * maths.DegToRad, Volume: size.Vector(), Radius: radius,
				Link: props.Link, Cooldown: props.Cooldown, DestIndex: -1,
			}
			if props.TargetRotation != nil {
				d.DestYaw = props.TargetRotation[1] * maths.DegToRad
			}
			if props.TargetPosition != nil {
				v := props.TargetPosition.Vector()
				d.DestPos = &v
			}
			s.doors = append(s.doors, d)
			doorIndex[e.ID] = len(s.doors) - 1
		}
	}
	// Resolve transport links to door indices after all doors are collected.
	for i := range s.doors {
		d := &s.doors[i]
		if d.Kind != doorTransport {
			continue
		}
		if d.Link != "" {
			target, ok := doorIndex[d.Link]
			if !ok {
				return fmt.Errorf("transport door %q links to missing door %q", d.ID, d.Link)
			}
			d.DestIndex = target
			if d.DestPos == nil {
				tp := s.doors[target].Position
				d.DestPos = &tp
				if d.DestYaw == 0 {
					d.DestYaw = s.doors[target].Yaw
				}
			}
		}
		if d.DestPos == nil {
			return fmt.Errorf("transport door %q has no destination", d.ID)
		}
		if d.Cooldown < 0 {
			d.Cooldown = 0
		}
	}
	if entrySpawn != "" {
		for _, e := range level.Entities {
			if e.ID == entrySpawn {
				for _, a := range s.actors {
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
	for _, inside := range s.doorInside {
		delete(inside, actor)
	}
}

func (s *Session) updateLevelTriggers(dt float32) {
	if len(s.checkpoints) == 0 && len(s.doors) == 0 && len(s.switches) == 0 {
		return
	}
	// Advance per-door cooldown timers.
	for _, cds := range s.doorCooldown {
		for actor, t := range cds {
			if t -= dt; t <= 0 {
				delete(cds, actor)
			} else {
				cds[actor] = t
			}
		}
	}
	for i := range s.switches {
		if s.switches[i].CooldownTimer > 0 {
			s.switches[i].CooldownTimer -= dt
			if s.switches[i].CooldownTimer < 0 {
				s.switches[i].CooldownTimer = 0
			}
		}
	}
	for _, a := range s.actors {
		if !a.Alive || a.Kind != KindKeen || a.Owner < 0 {
			continue
		}
		// Checkpoints activate once per actor as they enter the volume.
		for i := range s.checkpoints {
			cp := &s.checkpoints[i]
			if !insideVolume(a.Position, cp.Position, cp.Volume, cp.Radius) {
				continue
			}
			if prev, ok := s.savedCheck[a.ID]; ok && prev.ID == cp.ID {
				continue
			}
			s.savedCheck[a.ID] = checkpointState{
				ID: cp.ID, Position: cp.Position, Yaw: a.Yaw,
				Health: a.Health, Magazine: a.Magazine, SaveState: cp.SaveState,
			}
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventCheckpoint, Actor: a.ID, Slot: a.Owner,
				Point: cp.Position,
			})
		}
		for di := range s.doors {
			d := &s.doors[di]
			inside := insideVolume(a.Position, d.Position, d.Volume, d.Radius)
			if s.doorInside[di] == nil {
				s.doorInside[di] = make(map[ActorID]bool)
			}
			was := s.doorInside[di][a.ID]
			s.doorInside[di][a.ID] = inside
			if !inside || was {
				continue
			}
			if s.doorCooldown[di] != nil {
				if cd := s.doorCooldown[di][a.ID]; cd > 0 {
					continue
				}
			}
			switch d.Kind {
			case doorLevelExit, doorSublevel:
				if s.pendingTransit != nil {
					continue
				}
				s.pendingTransit = &Transition{
					Level: d.TargetLevel, Spawn: d.TargetSpawn,
					Return: d.ReturnSpawn, Done: d.Kind == doorLevelExit && d.TargetLevel == "",
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventLevelExit, Actor: a.ID, Slot: a.Owner, Point: d.Position,
				})
			case doorTransport:
				if d.DestPos == nil {
					continue
				}
				a.Position = *d.DestPos
				a.Velocity = maths.Vec3{}
				a.Yaw = d.DestYaw
				a.Grounded = false
				// Mark the arrival door as already occupied so the actor does not
				// immediately teleport back on the next tick.
				if d.DestIndex >= 0 {
					if s.doorInside[d.DestIndex] == nil {
						s.doorInside[d.DestIndex] = make(map[ActorID]bool)
					}
					s.doorInside[d.DestIndex][a.ID] = true
					if s.doorCooldown[d.DestIndex] == nil {
						s.doorCooldown[d.DestIndex] = make(map[ActorID]float32)
					}
					cd := d.Cooldown
					if cd <= 0 {
						cd = 0.75
					}
					s.doorCooldown[d.DestIndex][a.ID] = cd
				} else {
					// Explicit destination: remember the source door as cooldown.
					if s.doorCooldown[di] == nil {
						s.doorCooldown[di] = make(map[ActorID]float32)
					}
					cd := d.Cooldown
					if cd <= 0 {
						cd = 0.75
					}
					s.doorCooldown[di][a.ID] = cd
					s.doorInside[di][a.ID] = false
				}
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventTeleport, Actor: a.ID, Slot: a.Owner, Point: a.Position,
				})
			}
		}
		for si := range s.switches {
			sw := &s.switches[si]
			inside := insideVolume(a.Position, sw.Position, sw.Volume, sw.Radius)
			if sw.Inside == nil {
				sw.Inside = make(map[ActorID]bool)
			}
			was := sw.Inside[a.ID]
			sw.Inside[a.ID] = inside
			if !inside || was || sw.CooldownTimer > 0 || (sw.Once && sw.Activated) {
				continue
			}
			sw.Activated = true
			sw.CooldownTimer = sw.Cooldown
			s.activateSwitch(sw, a)
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventSwitch, Actor: a.ID, Slot: a.Owner, Point: sw.Position,
			})
		}
	}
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
