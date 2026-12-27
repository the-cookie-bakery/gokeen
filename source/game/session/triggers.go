package session

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"

// hasPhysicsTriggers reports whether the level physics world is available.
func (s *Session) hasPhysicsTriggers() bool {
	return s != nil && s.levelWorld != nil && s.levelWorld.Physics != nil
}

// triggerPointEntities returns entities whose physics trigger volume contains
// the world point.
func (s *Session) triggerPointEntities(point maths.Vec3) map[ecs.EntityID]bool {
	out := make(map[ecs.EntityID]bool)
	if s.hasPhysicsTriggers() == false {

		return out
	}

	for _, body_id := range s.levelWorld.Physics.OverlapTriggersPoint(point, physics.LayerTrigger) {
		body := s.levelWorld.Physics.Body(body_id)
		if body == nil || body.Owner == 0 {

			continue
		}

		out[ecs.EntityID(body.Owner)] = true
	}
	return out
}

// triggerCapsuleEntities returns entities whose physics trigger volume
// overlaps the actor capsule.
func (s *Session) triggerCapsuleEntities(actor *Actor) map[ecs.EntityID]bool {
	out := make(map[ecs.EntityID]bool)
	if actor == nil || s.hasPhysicsTriggers() == false {

		return out
	}

	capsule := profileCapsule(actor.Profile(), actor.Position)
	for _, body_id := range s.levelWorld.Physics.OverlapTriggers(capsule, physics.LayerTrigger) {
		body := s.levelWorld.Physics.Body(body_id)
		if body == nil || body.Owner == 0 {

			continue
		}

		out[ecs.EntityID(body.Owner)] = true
	}
	return out
}
