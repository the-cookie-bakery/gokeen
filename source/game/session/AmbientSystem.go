package session

import "gokeen/engine/ecs"

// AmbientSystem updates stale focus targets and alien vocalizations.
type AmbientSystem struct{ session *Session }

func (s *AmbientSystem) Name() string { return "ambient" }

func (s *AmbientSystem) Order() int { return 20 }

func (s *AmbientSystem) Step(world *ecs.World, dt float32) error {

	_ = world
	return s.session.stepAmbient(dt)

}
