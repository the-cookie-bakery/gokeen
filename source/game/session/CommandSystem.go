package session

import "gokeen/engine/ecs"

// CommandSystem converts human input and bot brains into per-actor commands.
type CommandSystem struct{ session *Session }

func (s *CommandSystem) Name() string { return "commands" }

func (s *CommandSystem) Order() int { return 30 }

func (s *CommandSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepCommands(dt)

}
