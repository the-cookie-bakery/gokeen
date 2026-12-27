package session

import "gokeen/engine/ecs"

// CombatSystem handles human weapons and alien attacks.
type CombatSystem struct{ session *Session }

func (s *CombatSystem) Name() string { return "combat" }

func (s *CombatSystem) Order() int { return 60 }

func (s *CombatSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepCombat(dt)

}
