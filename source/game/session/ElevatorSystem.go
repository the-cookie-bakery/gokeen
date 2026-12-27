package session

import "gokeen/engine/ecs"

// ElevatorSystem advances kinematic platforms.
type ElevatorSystem struct{ session *Session }

func (s *ElevatorSystem) Name() string { return "elevators" }

func (s *ElevatorSystem) Order() int { return 40 }

func (s *ElevatorSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepElevators(dt)

}
