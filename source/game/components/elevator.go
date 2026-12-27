package components

import maths "gokeen/engine/mathematics"

// ElevatorWaypoint is one stop on an elevator route.
type ElevatorWaypoint struct {
	Position maths.Vec3
	Wait     float32
}

// ElevatorState describes the route state machine.
type ElevatorState uint8

const (
	ElevatorIdle ElevatorState = iota
	ElevatorMoving
	ElevatorWaiting
)

// Elevator is a component-backed kinematic platform entity.
type Elevator struct {
	ID         string
	Position   maths.Vec3
	Points     []ElevatorWaypoint
	Index      int
	Dir        int
	Size       maths.Vec3
	Radius     float32
	Speed      float32
	Wait       float32
	Activation string
	Mode       string
	State      ElevatorState
	WaitTimer  float32
	Velocity   maths.Vec3
	Active     bool
	Riders     map[uint32]bool
}

// StartTrip starts an elevator from idle.
func (e *Elevator) StartTrip() {
	if e.State != ElevatorIdle || len(e.Points) < 2 {

		return
	}

	e.State = ElevatorMoving
	e.Active = true
	e.Dir = 1
	e.Index = 1
	e.WaitTimer = 0
}

// OnArrival advances the route when reaching the current waypoint.
func (e *Elevator) OnArrival() {
	wait := e.Points[e.Index].Wait
	if wait > 0 {

		e.State = ElevatorWaiting
		e.WaitTimer = wait
		return
	}

	e.ContinueRoute()
}

// ContinueRoute picks the next waypoint according to mode and direction.
func (e *Elevator) ContinueRoute() {
	n := len(e.Points)
	if n < 2 {

		e.State = ElevatorIdle
		e.Active = false
		return
	}

	if e.Mode == "loop" {

		if e.Index >= n-1 {

			e.Index = 0
		} else {

			e.Index++
		}

		e.Dir = 1
		e.State = ElevatorMoving
		return
	}

	if e.Dir > 0 {

		if e.Index >= n-1 {

			e.Dir = -1
			e.Index = n - 2
		} else {

			e.Index++
		}

		e.State = ElevatorMoving
		return
	}

	if e.Index <= 0 {

		e.Index = 0
		e.State = ElevatorIdle
		e.Active = false
		e.WaitTimer = 0
		return
	}

	e.Index--
	e.State = ElevatorMoving
}
