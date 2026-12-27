package session

import "gokeen/engine/ecs"

// TimersSystem ticks cooldowns, reload timers, and respawns.
type TimersSystem struct{ session *Session }

func (s *TimersSystem) Name() string { return "timers" }

func (s *TimersSystem) Order() int { return 10 }

func (s *TimersSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepTimers(dt)

}
