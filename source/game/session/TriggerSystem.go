package session

import "gokeen/engine/ecs"

// TriggerSystem updates level triggers and pickups.
type TriggerSystem struct{ session *Session }

func (s *TriggerSystem) Name() string { return "triggers" }

func (s *TriggerSystem) Order() int { return 70 }

func (s *TriggerSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepTriggers(dt)

}
