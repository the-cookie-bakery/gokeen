package session

import "gokeen/engine/ecs"
import "gokeen/engine/physics"
import "gokeen/game/components"

// attachActorPhysicsBody creates the actor's capsule body in the level physics
// world when one is available.
func (s *Session) attachActorPhysicsBody(entity_id ecs.EntityID, actor *Actor) {
	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	profile := actor.Profile()
	body_id := s.levelWorld.Physics.AddBody(physics.Body{
		Owner:    uint64(entity_id),
		Motion:   physics.MotionDynamic,
		Shape:    physics.ShapeCapsule,
		Position: actor.Position,
		Radius:   profile.Radius,
		Height:   profile.Height,
		Mass:     profile.Mass,
		Layer:    physics.LayerActor,
		Mask:     physics.LayerWorld | physics.LayerTrigger | physics.LayerKinematic,
	})
	_ = s.ecs.Set(entity_id, components.Collider{
		Body: body_id, Radius: profile.Radius, Height: profile.Height,
		Layer: physics.LayerActor, Mask: physics.LayerWorld | physics.LayerTrigger | physics.LayerKinematic,
	})
}

// syncActorPhysicsBody keeps the actor body position/velocity aligned with the
// authoritative actor state.
func (s *Session) syncActorPhysicsBody(entity_id ecs.EntityID, actor *Actor) {
	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	collider, ok := s.ecs.Get[components.Collider](entity_id)
	if ok == false || collider.Body == 0 {

		return
	}
	s.levelWorld.Physics.SetBodyPosition(collider.Body, actor.Position)
	if body := s.levelWorld.Physics.Body(collider.Body); body != nil {

		body.Velocity = actor.Velocity
		body.SupportVelocity = actor.SupportVelocity
	}
}

// attachElevatorPhysicsBody creates a kinematic box body for an elevator.
func (s *Session) attachElevatorPhysicsBody(entity_id ecs.EntityID, elevator *components.Elevator) {
	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	body_id := s.levelWorld.Physics.AddBody(physics.Body{
		Owner:       uint64(entity_id),
		Motion:      physics.MotionKinematic,
		Shape:       physics.ShapeBox,
		Position:    elevator.Position,
		HalfExtents: elevator.Size.Scale(0.5),
		Layer:       physics.LayerKinematic,
		Mask:        physics.LayerWorld | physics.LayerActor,
	})
	_ = s.ecs.Set(entity_id, components.Collider{
		Body: body_id, Height: elevator.Size.Y, Layer: physics.LayerKinematic, Mask: physics.LayerWorld | physics.LayerActor,
	})
}

// syncElevatorPhysicsBody updates a moving platform body.
func (s *Session) syncElevatorPhysicsBody(entity_id ecs.EntityID, elevator *components.Elevator) {
	if s.levelWorld == nil || s.levelWorld.Physics == nil {

		return
	}
	collider, ok := s.ecs.Get[components.Collider](entity_id)
	if ok == false || collider.Body == 0 {

		return
	}
	s.levelWorld.Physics.SetBodyPosition(collider.Body, elevator.Position)
	if body := s.levelWorld.Physics.Body(collider.Body); body != nil {

		body.Velocity = elevator.Velocity
	}
}
