package session

import "gokeen/engine/ecs"

// FinalizeSystem handles world falls and synchronizes ECS actor components.
type FinalizeSystem struct{ session *Session }

func (s *FinalizeSystem) Name() string { return "finalize" }

func (s *FinalizeSystem) Order() int { return 90 }

func (s *FinalizeSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepFinalize(dt)

}
