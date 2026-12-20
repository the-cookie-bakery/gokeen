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

type elevatorDef struct {
	ID         string
	Position   maths.Vec3
	Start      maths.Vec3
	Target     maths.Vec3
	Size       maths.Vec3
	Radius     float32
	Speed      float32
	Wait       float32
	PauseTimer float32
	Dir        int
	Active     bool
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
			s.elevators = append(s.elevators, elevatorDef{
				ID:       e.ID,
				Position: start,
				Start:    start,
				Target:   props.TargetPosition.Vector(),
				Size:     size.Vector(),
				Radius:   radius,
				Speed:    speed,
				Wait:     wait,
				Dir:      1,
				Active:   true,
			})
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

func (s *Session) updateElevators(dt float32) {
	for i := range s.elevators {
		e := &s.elevators[i]
		old := e.Position
		if e.Active {
			if e.PauseTimer > 0 {
				e.PauseTimer -= dt
			} else {
				goal := e.Target
				if e.Dir < 0 {
					goal = e.Start
				}
				delta := goal.Sub(e.Position)
				dist := delta.Length()
				step := e.Speed * dt
				if dist <= step || dist < 1e-5 {
					e.Position = goal
					e.Dir = -e.Dir
					e.PauseTimer = e.Wait
				} else {
					e.Position = e.Position.Add(delta.Scale(step / dist))
				}
			}
		}
		move := e.Position.Sub(old)
		if move.LengthSquared() == 0 {
			continue
		}
		oldTop := old.Y + e.Size.Y*0.5
		for _, a := range s.actors {
			if !a.Alive {
				continue
			}
			if !elevatorFootprintContains(a.Position, old, e.Size, 0.25) {
				continue
			}
			if math.Abs(float64(a.Position.Y-oldTop)) <= 0.25 {
				a.Position = a.Position.Add(move)
				a.Velocity.Y = 0
				a.Grounded = true
			}
		}
	}
}

func elevatorFootprintContains(pos, center, size maths.Vec3, margin float32) bool {
	return math.Abs(float64(pos.X-center.X)) <= float64(size.X*0.5+margin) &&
		math.Abs(float64(pos.Z-center.Z)) <= float64(size.Z*0.5+margin)
}

func (s *Session) applyElevatorSupport(a *Actor, prevY float32) {
	for i := range s.elevators {
		e := &s.elevators[i]
		top := e.Position.Y + e.Size.Y*0.5
		if !elevatorFootprintContains(a.Position, e.Position, e.Size, 0.25) {
			continue
		}
		if a.Position.Y <= top+0.12 && a.Position.Y >= top-0.5 &&
			prevY >= top-0.35 && a.Velocity.Y <= 0.5 {
			a.Position.Y = top
			a.Velocity.Y = 0
			a.Grounded = true
		}
	}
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
		s.elevators[sw.LinkElevator].Active = !s.elevators[sw.LinkElevator].Active
	}
}
