package session

import (
	"fmt"
	"math"
	"strings"

	"gokeen/engine/ecs"
	maths "gokeen/engine/mathematics"
	"gokeen/game/components"
	"gokeen/levels"
)

// PoleClimbSpeed is the vertical movement speed while climbing a pole.
const PoleClimbSpeed float32 = 4.5

// ElevatorView is the read-only state presentation/netplay needs for a moving
// platform. Point is the platform volume centre.
type ElevatorView struct {
	ID       string
	Point    maths.Vec3
	Size     maths.Vec3
	Velocity maths.Vec3
	State    uint8
}

func (s *Session) configureKeenMechanics(level *levels.Level) error {
	doorEntities := map[string]ecs.EntityID{}
	elevatorEntities := map[string]ecs.EntityID{}
	type pendingSwitch struct {
		entity_id ecs.EntityID
		link      string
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
			entity_id := s.entityForSource(e.ID)
			key_door := components.KeyDoor{
				ID:       e.ID,
				Position: e.Transform.Position.Vector().Add(props.OffsetVector().Vector()),
				Size:     size.Vector(),
				Radius:   radius,
				Key:      key,
			}
			if old, found := s.ecs.Get[components.KeyDoor](entity_id); found == true {
				key_door.Open = old.Open
			}
			if err := s.ecs.Set(entity_id, key_door); err != nil {
				return err
			}
			doorEntities[e.ID] = entity_id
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
			if err := s.ecs.Set(entity_id, elev); err != nil {
				return err
			}
			stored_elevator, _ := s.ecs.Get[components.Elevator](entity_id)
			if stored_elevator != nil {
				s.attachElevatorPhysicsBody(entity_id, stored_elevator)
			}
			elevatorEntities[e.ID] = entity_id
		case "pickup":
			props, err := levels.DecodeEntityProps[levels.PickupProps](e)
			if err != nil {
				return fmt.Errorf("pickup %q: %w", e.ID, err)
			}
			entity_id := s.entityForSource(e.ID)
			pickup := components.Pickup{
				ID:       e.ID,
				Item:     props.Item,
				Amount:   props.Amount,
				Score:    props.Score,
				Position: e.Transform.Position.Vector(),
				Radius:   1.5,
			}
			if old, found := s.ecs.Get[components.Pickup](entity_id); found == true {
				pickup.Collected = old.Collected
			}
			if err := s.ecs.Set(entity_id, pickup); err != nil {
				return err
			}
		case "switch":
			props, err := levels.DecodeEntityProps[levels.SwitchProps](e)
			if err != nil {
				return fmt.Errorf("switch %q: %w", e.ID, err)
			}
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
			if err := s.ecs.Set(entity_id, sw); err != nil {
				return err
			}
			pending = append(pending, pendingSwitch{entity_id: entity_id, link: props.Link})
		}
	}
	for _, ps := range pending {
		sw, ok := s.ecs.Get[components.Switch](ps.entity_id)
		if ok == false {
			continue
		}
		if idx, found := doorEntities[ps.link]; found {
			sw.LinkDoor = idx
		} else if idx, found := elevatorEntities[ps.link]; found {
			sw.LinkElevator = idx
		} else {
			return fmt.Errorf("switch %q links to missing key door or elevator %q", sw.ID, ps.link)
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
				if !a.Alive || !e.Riders[uint32(a.ID)] {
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
		if e.State == components.ElevatorMoving && e.Position.Distance(e.Points[e.Index].Position) < 1e-4 {
			e.OnArrival()
		}
		s.syncElevatorPhysicsBody(entity_id, e)
	})
}

func elevatorFootprintContains(pos, center, size maths.Vec3, margin float32) bool {
	return math.Abs(float64(pos.X-center.X)) <= float64(size.X*0.5+margin) &&
		math.Abs(float64(pos.Z-center.Z)) <= float64(size.Z*0.5+margin)
}

func (s *Session) applyElevatorSupport(a *Actor, prevY float32) {
	oldSupport := a.SupportVelocity
	a.SupportVelocity = maths.Vec3{}
	supported := false
	verticalVel := a.Velocity.Y + a.Momentum.Y
	for _, e := range s.ecs.Store[components.Elevator]().Values() {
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
			if !e.Riders[uint32(a.ID)] {
				e.Riders[uint32(a.ID)] = true
				if e.Activation == levels.ElevatorActivationRider {
					e.StartTrip()
				}
			}
			break
		}
	}
	if supported {
		return
	}
	for _, e := range s.ecs.Store[components.Elevator]().Values() {
		if e.Riders[uint32(a.ID)] {
			delete(e.Riders, uint32(a.ID))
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
func (s *Session) actorOnPole(a *Actor) bool {
	if s.ecs.Store[components.PoleVolume]().Len() == 0 {
		return false
	}
	hits := s.triggerCapsuleEntities(a)
	has_physics := s.hasPhysicsTriggers()
	on_pole := false
	s.ecs.Store[components.PoleVolume]().Each(func(entity_id ecs.EntityID, p *components.PoleVolume) {
		if on_pole {
			return
		}
		if has_physics == true {
			if hits[entity_id] {
				on_pole = true
			}
			return
		}
		if actorOverlapsTileVolume(a, p.Min, p.Max) {
			on_pole = true
		}
	})
	return on_pole
}

func actorOverlapsTileVolume(a *Actor, min, max maths.Vec3) bool {
	prof := a.Profile()
	if a.Position.X+prof.Radius <= min.X || a.Position.X-prof.Radius >= max.X {
		return false
	}
	if a.Position.Z+prof.Radius <= min.Z || a.Position.Z-prof.Radius >= max.Z {
		return false
	}
	if a.Position.Y+prof.Height <= min.Y || a.Position.Y >= max.Y {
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
	for idx, a := range s.actorList() {
		if !a.Alive || a.Kind != KindKeen {
			continue
		}
		hits := s.triggerCapsuleEntities(a)
		has_physics := s.hasPhysicsTriggers()
		s.ecs.Store[components.KeyDoor]().Each(func(entity_id ecs.EntityID, d *components.KeyDoor) {
			if d.Open {
				return
			}
			if has_physics == true {
				if hits[entity_id] == false {

					return
				}
			} else if !actorOverlapsVolume(a, d.Position, d.Size, d.Radius) {
				return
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
		})
	}
}

func (s *Session) applyHazardTiles() {
	if s.ecs.Store[components.HazardVolume]().Len() == 0 {
		return
	}
	for _, a := range s.actorList() {
		if !a.Alive || a.SpawnProtection > 0 {
			continue
		}
		hits := s.triggerCapsuleEntities(a)
		has_physics := s.hasPhysicsTriggers()
		var hit_hazard *components.HazardVolume
		s.ecs.Store[components.HazardVolume]().Each(func(entity_id ecs.EntityID, h *components.HazardVolume) {
			if hit_hazard != nil {
				return
			}
			if has_physics == true {
				if hits[entity_id] {
					hit_hazard = h
				}
				return
			}
			center := h.Min.Add(h.Max).Scale(0.5)
			size := h.Max.Sub(h.Min)
			if actorOverlapsVolume(a, center, size, 0) {
				hit_hazard = h
			}
		})
		for _, h := range []*components.HazardVolume{hit_hazard} {
			if h == nil {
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
	if s.ecs.Store[components.Pickup]().Len() == 0 {
		return
	}
	s.ecs.Store[components.Pickup]().Each(func(entity_id ecs.EntityID, p *components.Pickup) {
		if p.Collected {
			return
		}
		for _, a := range s.actorList() {
			if !a.Alive || a.Kind != KindKeen {
				continue
			}
			if s.hasPhysicsTriggers() == true {
				hits := s.triggerCapsuleEntities(a)
				if hits[entity_id] == false {
					continue
				}
			} else {
				dx := a.Position.X - p.Position.X
				dz := a.Position.Z - p.Position.Z
				if dx*dx+dz*dz > p.Radius*p.Radius {
					continue
				}
				if math.Abs(float64(a.Position.Y-p.Position.Y)) > 2.5 {
					continue
				}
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
	})
}

func (s *Session) applyPickup(a *Actor, p *components.Pickup) bool {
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

func (s *Session) activateSwitch(sw *components.Switch, actor *Actor) {
	if sw.LinkDoor != 0 {
		if d, ok := s.ecs.Get[components.KeyDoor](sw.LinkDoor); ok == true {
			if !d.Open {
				d.Open = true
				s.events = append(s.events, Event{
					Tick: s.tick, Type: EventDoorOpen, Actor: actor.ID, Slot: actor.Owner,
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

// elevatorRouteEqual reports whether two elevator definitions share geometry
// and waypoint routes, allowing runtime state to be preserved on live patches.
func elevatorRouteEqual(a, b components.Elevator) bool {
	if a.Size != b.Size || len(a.Points) != len(b.Points) {

		return false
	}
	for i := range a.Points {
		if a.Points[i] != b.Points[i] {

			return false
		}
	}
	return true
}
