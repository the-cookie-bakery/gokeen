package session

import "gokeen/engine/ecs"

// ScriptSystem dispatches events and ticks script components.
type ScriptSystem struct{ session *Session }

func (s *ScriptSystem) Name() string { return "scripts" }

func (s *ScriptSystem) Order() int { return 80 }

func (s *ScriptSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepScripts(dt)

}
