package session

import (
	"fmt"
	"math"
	"strings"

	maths "gokeen/engine/mathematics"
	"gokeen/levels"
)

// PoleClimbSpeed is the vertical movement speed while climbing a pole.
const PoleClimbSpeed float32 = 4.5

type pickupDef struct {
	ID        string
	Item      string
	Amount    int
	Score     int
	Position  maths.Vec3
	Radius    float32
	Collected bool
}

type keyDoorDef struct {
	ID       string
	Position maths.Vec3
	Size     maths.Vec3
	Radius   float32
	Key      uint8
	Open     bool
}

type elevatorWaypoint struct {
	Position maths.Vec3
	Wait     float32
}

type elevatorState uint8

const (
	elevatorIdle elevatorState = iota
	elevatorMoving
	elevatorWaiting
)

// ElevatorView is the read-only state presentation/netplay needs for a moving
// platform. Point is the platform volume centre.
type ElevatorView struct {
	ID       string
	Point    maths.Vec3
	Size     maths.Vec3
	Velocity maths.Vec3
	State    uint8
}

type elevatorDef struct {
	ID         string
	Position   maths.Vec3
	Points     []elevatorWaypoint // index 0 is the resting position
	Index      int                // current target/occupied waypoint
	Dir        int
	Size       maths.Vec3
	Radius     float32
	Speed      float32
	Wait       float32
	Activation string
	Mode       string
	State      elevatorState
	WaitTimer  float32
	Velocity   maths.Vec3
	Active     bool
	Riders     map[ActorID]bool
}

type switchDef struct {
	ID            string
	Position      maths.Vec3
	Volume        maths.Vec3
	Radius        float32
	Cooldown      float32
	CooldownTimer float32
	Once          bool
	Activated     bool
	LinkDoor      int
	LinkElevator  int
	Inside        map[ActorID]bool
}

func (s *Session) configureKeenMechanics(level *levels.Level) error {
	s.hazards = levels.HazardTileVolumes(level)
	s.poles = levels.PoleTileVolumes(level)

	doorIndex := map[string]int{}
	elevatorIndex := map[string]int{}
	type pendingSwitch struct {
		sw   switchDef
		link string
	}
	var pending []pendingSwitch

	for _, e := range level.Entities {
		switch e.Type {
		case "key_door":
			props, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
			if err != nil {
				return fmt.Errorf("key door %q: %w", e.ID, err)
			}
			key := KeyMask(props.Key)
			if key == 0 {
				return fmt.Errorf("key door %q has invalid key %q", e.ID, props.Key)
			}
			size, radius := props.ResolveVolume(levels.Vec3{1, 3, 1})
			s.keyDoors = append(s.keyDoors, keyDoorDef{
				ID:       e.ID,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Size:     size.Vector(),
				Radius:   radius,
				Key:      key,
			})
			doorIndex[e.ID] = len(s.keyDoors) - 1
		case "elevator":
			props, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
			if err != nil {
				return fmt.Errorf("elevator %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{2, 1, 2})
			speed := props.Speed
			if speed <= 0 {
				speed = 3
			}
			wait := props.Wait
			if wait < 0 {
				wait = 0
			}
			start := e.Transform.Position.Vector().Add(props.OffsetVector().Vector())
			points := []elevatorWaypoint{{Position: start, Wait: wait}}
			if len(props.Path) > 0 {
				for _, wp := range props.Path {
					points = append(points, elevatorWaypoint{Position: wp.Position.Vector(), Wait: wp.Wait})
				}
			} else {
				points = append(points, elevatorWaypoint{Position: props.TargetPosition.Vector(), Wait: wait})
			}
			activation := props.Activation
			if activation == "" {
				activation = levels.ElevatorActivationRider
			}
			mode := props.Mode
			if mode == "" {
				mode = levels.ElevatorModePingPong
			}
			elev := elevatorDef{
				ID: e.ID, Position: start, Points: points,
				Index: 0, Dir: 1,
				Size: size.Vector(), Radius: radius, Speed: speed, Wait: wait,
				Activation: activation, Mode: mode,
				Riders: make(map[ActorID]bool),
			}
			if activation == levels.ElevatorActivationAuto {
				elev.startTrip()
			}
			s.elevators = append(s.elevators, elev)
			elevatorIndex[e.ID] = len(s.elevators) - 1
		case "pickup":
			props, err := levels.DecodeEntityProps[levels.PickupProps](e)
			if err != nil {
				return fmt.Errorf("pickup %q: %w", e.ID, err)
			}
			s.pickups = append(s.pickups, pickupDef{
				ID:       e.ID,
				Item:     props.Item,
				Amount:   props.Amount,
				Score:    props.Score,
				Position: e.Transform.Position.Vector(),
				Radius:   1.5,
			})
		case "switch":
			props, err := levels.DecodeEntityProps[levels.SwitchProps](e)
			if err != nil {
				return fmt.Errorf("switch %q: %w", e.ID, err)
			}
			size, radius := props.ResolveVolume(levels.Vec3{1, 2, 1})
			pending = append(pending, pendingSwitch{
				sw: switchDef{
					ID:           e.ID,
					Position:     e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
					Volume:       size.Vector(),
					Radius:       radius,
					Cooldown:     props.Cooldown,
					Once:         props.Once,
					LinkDoor:     -1,
					LinkElevator: -1,
					Inside:       make(map[ActorID]bool),
				},
				link: props.Link,
			})
		}
	}
	for _, ps := range pending {
		sw := ps.sw
		if idx, ok := doorIndex[ps.link]; ok {
			sw.LinkDoor = idx
		} else if idx, ok := elevatorIndex[ps.link]; ok {
			sw.LinkElevator = idx
		} else {
			return fmt.Errorf("switch %q links to missing key door or elevator %q", sw.ID, ps.link)
		}
		s.switches = append(s.switches, sw)
	}
	return nil
}

func (e *elevatorDef) startTrip() {
	if e.State != elevatorIdle || len(e.Points) < 2 {
		return
	}
	e.State = elevatorMoving
	e.Active = true
	e.Dir = 1
	e.Index = 1
	e.WaitTimer = 0
}

func (e *elevatorDef) onArrival() {
	wait := e.Points[e.Index].Wait
	if wait > 0 {
		e.State = elevatorWaiting
		e.WaitTimer = wait
		return
	}
	e.continueRoute()
}

func (e *elevatorDef) continueRoute() {
	n := len(e.Points)
	if n < 2 {
		e.State = elevatorIdle
		e.Active = false
		return
	}
	if e.Mode == levels.ElevatorModeLoop {
		if e.Index >= n-1 {
			e.Index = 0
		} else {
			e.Index++
		}
		e.Dir = 1
		e.State = elevatorMoving
		return
	}
	if e.Dir > 0 {
		if e.Index >= n-1 {
			e.Dir = -1
			e.Index = n - 2
		} else {
			e.Index++
		}
		e.State = elevatorMoving
		return
	}
	if e.Index <= 0 {
		e.Index = 0
		e.State = elevatorIdle
		e.Active = false
		e.WaitTimer = 0
		return
	}
	e.Index--
	e.State = elevatorMoving
}

// Elevators returns read-only presentation/netplay state for every elevator.
func (s *Session) Elevators() []ElevatorView {
	out := make([]ElevatorView, len(s.elevators))
	for i, e := range s.elevators {
		out[i] = ElevatorView{
			ID: e.ID, Point: e.Position, Size: e.Size, Velocity: e.Velocity, State: uint8(e.State),
		}
	}
	return out
}

func (s *Session) updateElevators(dt float32) {
	for i := range s.elevators {
		e := &s.elevators[i]
		old := e.Position
		if e.State == elevatorWaiting {
			e.WaitTimer -= dt
			if e.WaitTimer <= 0 {
				e.WaitTimer = 0
				e.continueRoute()
			}
		}
		if e.State == elevatorMoving {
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
			// Validate the carry against static geometry before committing it.
			// If a rider would be pushed into a wall/ceiling, the platform holds
			// position this tick instead of clipping or crushing them.
			blocked := false
			type movedRider struct {
				actor *Actor
				pos   maths.Vec3
			}
			moved := make([]movedRider, 0, len(e.Riders))
			for _, a := range s.actors {
				if !a.Alive || !e.Riders[a.ID] {
					continue
				}
				oldPos := a.Position
				want := oldPos.Add(move)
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
			if blocked {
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
		if e.State == elevatorMoving && e.Position.Distance(e.Points[e.Index].Position) < 1e-4 {
			e.onArrival()
		}
	}
}

func elevatorFootprintContains(pos, center, size maths.Vec3, margin float32) bool {
	return math.Abs(float64(pos.X-center.X)) <= float64(size.X*0.5+margin) &&
		math.Abs(float64(pos.Z-center.Z)) <= float64(size.Z*0.5+margin)
}

func (s *Session) applyElevatorSupport(a *Actor, prevY float32) {
	// Support velocity from the previous tick becomes inherited momentum if
	// the actor jumped or walked off. Jumps already moved it in the kernel.
	oldSupport := a.SupportVelocity
	a.SupportVelocity = maths.Vec3{}
	supported := false
	verticalVel := a.Velocity.Y + a.Momentum.Y
	for i := range s.elevators {
		e := &s.elevators[i]
		top := e.Position.Y + e.Size.Y*0.5
		if !elevatorFootprintContains(a.Position, e.Position, e.Size, 0.25) {
			continue
		}
		if a.Position.Y <= top+0.16 && a.Position.Y >= top-0.5 &&
			prevY >= top-0.35 && verticalVel <= 0.5 {
			a.Position.Y = top
			a.Velocity.Y = 0
			a.Momentum.Y = 0
			a.Grounded = true
			a.SupportVelocity = e.Velocity
			supported = true
			if !e.Riders[a.ID] {
				e.Riders[a.ID] = true
				if e.Activation == levels.ElevatorActivationRider {
					e.startTrip()
				}
			}
			break
		}
	}
	if supported {
		return
	}
	for i := range s.elevators {
		e := &s.elevators[i]
		if e.Riders[a.ID] {
			delete(e.Riders, a.ID)
		}
	}
	if oldSupport.LengthSquared() > 0 {
		a.Momentum = a.Momentum.Add(oldSupport)
		a.momentumClamp()
	}
}

func (a *Actor) momentumClamp() {
	limit := a.Profile().MaxMomentum
	if limit <= 0 {
		return
	}
	if a.Momentum.LengthSquared() > limit*limit {
		a.Momentum = a.Momentum.Normalize().Scale(limit)
	}
}

// resolveElevatorBoxes keeps actors solid against moving platforms from the
// side and below. Top-surface support is handled by applyElevatorSupport.
func (s *Session) resolveElevatorBoxes(a *Actor, prevY float32) {
	if len(s.elevators) == 0 || !a.Alive {
		return
	}
	p := a.Profile()
	for i := range s.elevators {
		e := &s.elevators[i]
		half := e.Size.Scale(0.5)
		minX, maxX := e.Position.X-half.X, e.Position.X+half.X
		minY, maxY := e.Position.Y-half.Y, e.Position.Y+half.Y
		minZ, maxZ := e.Position.Z-half.Z, e.Position.Z+half.Z
		aMinX, aMaxX := a.Position.X-p.Radius, a.Position.X+p.Radius
		aMinY, aMaxY := a.Position.Y, a.Position.Y+p.Height
		aMinZ, aMaxZ := a.Position.Z-p.Radius, a.Position.Z+p.Radius
		if aMaxX <= minX || aMinX >= maxX || aMaxY <= minY || aMinY >= maxY || aMaxZ <= minZ || aMinZ >= maxZ {
			continue
		}
		// Standing on or landing on the top is left to support resolution.
		if prevY >= maxY-0.25 && a.Velocity.Y+a.Momentum.Y <= 0.5 {
			continue
		}
		// Head hit from below.
		if a.Velocity.Y+a.Momentum.Y > 0 && aMaxY-p.Radius <= maxY && prevY+p.Height <= minY+0.3 {
			a.Position.Y = minY - p.Height
			a.Velocity.Y = 0
			if a.Momentum.Y > 0 {
				a.Momentum.Y = 0
			}
			continue
		}
		// Side push-out along the smaller horizontal penetration.
		overlapX := minf(aMaxX, maxX) - maxf(aMinX, minX)
		overlapZ := minf(aMaxZ, maxZ) - maxf(aMinZ, minZ)
		if overlapX < overlapZ {
			if a.Position.X < e.Position.X {
				a.Position.X -= overlapX
			} else {
				a.Position.X += overlapX
			}
			a.Velocity.X = 0
			if (a.Position.X < e.Position.X && a.Momentum.X > 0) || (a.Position.X >= e.Position.X && a.Momentum.X < 0) {
				a.Momentum.X = 0
			}
		} else {
			if a.Position.Z < e.Position.Z {
				a.Position.Z -= overlapZ
			} else {
				a.Position.Z += overlapZ
			}
			a.Velocity.Z = 0
			if (a.Position.Z < e.Position.Z && a.Momentum.Z > 0) || (a.Position.Z >= e.Position.Z && a.Momentum.Z < 0) {
				a.Momentum.Z = 0
			}
		}
	}
}

func minf(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxf(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func (s *Session) actorOnPole(a *Actor) bool {
	for _, p := range s.poles {
		if actorOverlapsTileVolume(a, p) {
			return true
		}
	}
	return false
}

func actorOverlapsTileVolume(a *Actor, v levels.TileVolume) bool {
	prof := a.Profile()
	if a.Position.X+prof.Radius <= v.Min.X || a.Position.X-prof.Radius >= v.Max.X {
		return false
	}
	if a.Position.Z+prof.Radius <= v.Min.Z || a.Position.Z-prof.Radius >= v.Max.Z {
		return false
	}
	if a.Position.Y+prof.Height <= v.Min.Y || a.Position.Y >= v.Max.Y {
		return false
	}
	return true
}

func actorOverlapsVolume(a *Actor, center, size maths.Vec3, radius float32) bool {
	prof := a.Profile()
	if radius > 0 {
		// Sphere vs actor vertical box.
		closestY := clampFloat(center.Y, a.Position.Y, a.Position.Y+prof.Height)
		closestX := clampFloat(center.X, a.Position.X-prof.Radius, a.Position.X+prof.Radius)
		closestZ := clampFloat(center.Z, a.Position.Z-prof.Radius, a.Position.Z+prof.Radius)
		d := maths.V3(center.X-closestX, center.Y-closestY, center.Z-closestZ)
		return d.LengthSquared() <= radius*radius
	}
	halfX, halfY, halfZ := size.X*0.5, size.Y*0.5, size.Z*0.5
	return a.Position.X+prof.Radius > center.X-halfX &&
		a.Position.X-prof.Radius < center.X+halfX &&
		a.Position.Y+prof.Height > center.Y-halfY &&
		a.Position.Y < center.Y+halfY &&
		a.Position.Z+prof.Radius > center.Z-halfZ &&
		a.Position.Z-prof.Radius < center.Z+halfZ
}

func clampFloat(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (s *Session) resolveKeyDoorBlocking(prevPositions []maths.Vec3) {
	for idx, a := range s.actors {
		if !a.Alive || a.Kind != KindKeen {
			continue
		}
		for di := range s.keyDoors {
			d := &s.keyDoors[di]
			if d.Open {
				continue
			}
			if !actorOverlapsVolume(a, d.Position, d.Size, d.Radius) {
				continue
			}
			if a.Keys&d.Key != 0 {
				a.Keys &^= d.Key
				d.Open = true
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventDoorOpen, Actor: a.ID, Slot: a.Owner,
					Team: a.Team, Point: d.Position,
				})
			} else if idx < len(prevPositions) {
				a.Position = prevPositions[idx]
				a.Velocity.X = 0
				a.Velocity.Z = 0
			}
		}
	}
}

func (s *Session) applyHazardTiles() {
	if len(s.hazards) == 0 {
		return
	}
	for _, a := range s.actors {
		if !a.Alive || a.SpawnProtection > 0 {
			continue
		}
		for _, h := range s.hazards {
			center := h.Min.Add(h.Max).Scale(0.5)
			size := h.Max.Sub(h.Min)
			if !actorOverlapsVolume(a, center, size, 0) {
				continue
			}
			a.Alive = false
			a.RespawnTimer = 0.75
			a.Velocity = maths.Vec3{}
			a.Momentum = maths.Vec3{}
			a.SupportVelocity = maths.Vec3{}
			a.Charge = ChargeNone
			a.ChargeTimer = 0
			a.ChargeHit = false
			a.Reloading = false
			a.ReloadTimer = 0
			a.Focus = 0
			a.path = nil
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventHazard, Actor: a.ID, Slot: a.Owner,
				Team: a.Team, Point: a.Position,
			})
			break
		}
	}
}

func (s *Session) updatePickups() {
	if len(s.pickups) == 0 {
		return
	}
	for i := range s.pickups {
		p := &s.pickups[i]
		if p.Collected {
			continue
		}
		for _, a := range s.actors {
			if !a.Alive || a.Kind != KindKeen {
				continue
			}
			dx := a.Position.X - p.Position.X
			dz := a.Position.Z - p.Position.Z
			if dx*dx+dz*dz > p.Radius*p.Radius {
				continue
			}
			if math.Abs(float64(a.Position.Y-p.Position.Y)) > 2.5 {
				continue
			}
			if !s.applyPickup(a, p) {
				continue
			}
			p.Collected = true
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventPickup, Actor: a.ID, Slot: a.Owner,
				Team: a.Team, Point: p.Position,
			})
			break
		}
	}
}

func (s *Session) applyPickup(a *Actor, p *pickupDef) bool {
	item := strings.ToLower(strings.TrimSpace(p.Item))
	score := p.Score
	defaultScore := func(v int) int {
		if score == 0 {
			return v
		}
		return score
	}
	switch item {
	case "blue_key", "key_blue":
		a.Keys |= KeyBlue
		score = defaultScore(100)
	case "yellow_key", "key_yellow":
		a.Keys |= KeyYellow
		score = defaultScore(100)
	case "red_key", "key_red":
		a.Keys |= KeyRed
		score = defaultScore(100)
	case "green_key", "key_green":
		a.Keys |= KeyGreen
		score = defaultScore(100)
	case "pogo":
		if !s.Rules.PogoAllowed {
			return false
		}
		a.PogoEnabled = true
		score = defaultScore(100)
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
		score = defaultScore(100)
	case "pizza":
		amount := p.Amount
		if amount <= 0 {
			amount = 25
		}
		a.Health += amount
		if a.Health > a.MaxHealth {
			a.Health = a.MaxHealth
		}
	case "soda":
		amount := p.Amount
		if amount <= 0 {
			amount = 10
		}
		if a.Ammo >= 0 {
			a.Ammo += amount
		}
	case "lollipop", "book", "bear":
		score = defaultScore(50)
	default:
		if score <= 0 {
			return false
		}
	}
	a.PickupScore += score
	return true
}

func (s *Session) activateSwitch(sw *switchDef, actor *Actor) {
	if sw.LinkDoor >= 0 && sw.LinkDoor < len(s.keyDoors) {
		d := &s.keyDoors[sw.LinkDoor]
		if !d.Open {
			d.Open = true
			s.events = append(s.events, Event{
				Tick: s.tick, Type: EventDoorOpen, Actor: actor.ID, Slot: actor.Owner,
				Team: actor.Team, Point: d.Position,
			})
		}
	}
	if sw.LinkElevator >= 0 && sw.LinkElevator < len(s.elevators) {
		s.elevators[sw.LinkElevator].startTrip()
	}
}
