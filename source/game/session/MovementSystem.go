package session

import "gokeen/engine/ecs"

// MovementSystem moves actors and resolves door/hazard/actor collisions.
type MovementSystem struct{ session *Session }

func (s *MovementSystem) Name() string { return "movement" }

func (s *MovementSystem) Order() int { return 50 }

func (s *MovementSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepMovement(dt)

}
