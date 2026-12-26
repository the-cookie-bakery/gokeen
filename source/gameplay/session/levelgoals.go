package session

import (
	"fmt"
	"math"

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
	// ExitPos/ExitYaw are this door's arrival gateway. Entering a linked door
	// teleports the actor here, outside this door's trigger.
	ExitPos *maths.Vec3
	ExitYaw float32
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
				ExitYaw: e.Transform.Rotation[1] * maths.DegToRad,
			}
			if props.TargetRotation != nil {
				d.DestYaw = props.TargetRotation[1] * maths.DegToRad
			}
			if props.TargetPosition != nil {
				v := props.TargetPosition.Vector()
				d.DestPos = &v
			}
			if props.ExitPosition != nil {
				v := props.ExitPosition.Vector()
				d.ExitPos = &v
			}
			if props.ExitRotation != nil {
				d.ExitYaw = props.ExitRotation[1] * maths.DegToRad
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
				if s.doors[target].ExitPos != nil {
					tp := *s.doors[target].ExitPos
					d.DestPos = &tp
					d.DestYaw = s.doors[target].ExitYaw
				} else {
					// Compatibility fallback for old levels without explicit
					// exit_position. New levels are validated to require it.
					tp := s.doors[target].Position
					d.DestPos = &tp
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
	out := make([]DoorView, len(s.doors))
	for i, d := range s.doors {
		var dest *maths.Vec3
		if d.DestPos != nil {
			v := *d.DestPos
			dest = &v
		}
		out[i] = DoorView{
			ID: d.ID, Position: d.Position, Yaw: d.Yaw,
			Volume: d.Volume, Radius: d.Radius, Link: d.Link,
			DestPos: dest, DestYaw: d.DestYaw,
		}
	}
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
			inside := insideDoorTrigger(a.Position, d)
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
				a.Momentum = maths.Vec3{}
				a.SupportVelocity = maths.Vec3{}
				// Rotate the player's facing through the portal pair instead of
				// snapping to the exit yaw. Walking straight in emerges facing
				// away from the destination door; diagonal entry preserves its
				// angle relative to the doorway.
				outDir := TransformPortalDirection(AimDirection(a.Yaw, 0), d.Yaw, d.DestYaw)
				if outDir.LengthSquared() < 1e-8 {
					outDir = AimDirection(d.DestYaw, 0)
				}
				a.Yaw = YawFromDirection(outDir)
				a.Pitch = 0
				a.Grounded = false
				// The exit gateway is outside the door trigger, so the actor is
				// no longer "inside" any door. Source cooldown is only a safety
				// net for malformed legacy levels whose targets overlap a door.
				s.clearDoorInsideFor(a.ID)
				if s.doorCooldown[di] == nil {
					s.doorCooldown[di] = make(map[ActorID]float32)
				}
				cd := d.Cooldown
				if cd <= 0 {
					cd = 0.5
				}
				s.doorCooldown[di][a.ID] = cd
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventTeleport, Actor: a.ID, Slot: a.Owner,
					Point: a.Position, Direction: AimDirection(a.Yaw, 0),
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
func insideDoorTrigger(pos maths.Vec3, d *doorDef) bool {
	if d.Kind != doorTransport || d.Radius > 0 || d.Volume.X <= 0 || d.Volume.Y <= 0 {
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
