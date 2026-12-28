package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"

// Predictor runs the same movement kernel locally for a client's own Keen so
// input feels immediate between server snapshots. It intentionally ignores
// remote actors and weapon simulation; those remain host-authoritative.
type Predictor struct {
	World     *physics.Mesh
	Actor     Actor
	Elevators []ElevatorView

	physicsWorld   *physics.World
	moveSpace      physics.Space
	elevatorBodies map[string]physics.BodyID
}

func NewPredictor(world *physics.Mesh, initial Actor) *Predictor {

	physics_world := physics.NewWorld(world)
	return &Predictor{
		World:          world,
		Actor:          initial,
		physicsWorld:   physics_world,
		moveSpace:      physics_world.FilteredSpace(physics.LayerWorld | physics.LayerKinematic),
		elevatorBodies: make(map[string]physics.BodyID),
	}

}

// SetElevators refreshes the replicated moving-platform state used by local
// prediction. The predictor advances them with their authoritative velocity
// between snapshots.
func (p *Predictor) SetElevators(elevators []ElevatorView) {

	if p == nil {
		return
	}
	p.Elevators = append(p.Elevators[:0], elevators...)
	if p.physicsWorld == nil {

		p.physicsWorld = physics.NewWorld(p.World)
		p.moveSpace = p.physicsWorld.FilteredSpace(physics.LayerWorld | physics.LayerKinematic)
		p.elevatorBodies = make(map[string]physics.BodyID)

	}
	active := make(map[string]bool, len(p.Elevators))
	for i := range p.Elevators {

		e := &p.Elevators[i]
		active[e.ID] = true
		if body_id, ok := p.elevatorBodies[e.ID]; ok == true {

			p.physicsWorld.SetBodyPosition(body_id, e.Point)
			if body := p.physicsWorld.Body(body_id); body != nil {
				body.Velocity = e.Velocity
			}
			continue

		}
		size := e.Size
		if size.LengthSquared() < 1e-6 {
			size = maths.V3(2, 1, 2)
		}
		p.elevatorBodies[e.ID] = p.physicsWorld.AddBody(physics.Body{
			Motion: physics.MotionKinematic, Shape: physics.ShapeBox,
			Position: e.Point, HalfExtents: size.Scale(0.5),
			Layer: physics.LayerKinematic, Mask: physics.LayerWorld | physics.LayerActor,
		})

	}
	for id, body_id := range p.elevatorBodies {
		if active[id] == false {

			p.physicsWorld.RemoveBody(body_id)
			delete(p.elevatorBodies, id)

		}
	}

}

func (p *Predictor) Step(cmd Command, dt float32) {

	if p == nil || dt <= 0 || p.Actor.Alive == false {
		return
	}
	p.Actor.Yaw = cmd.Yaw
	p.Actor.Pitch = cmd.Pitch
	p.Actor.updateSpecial(cmd, dt)
	forward := maths.V3(float32(math.Sin(float64(cmd.Yaw))), 0, -float32(math.Cos(float64(cmd.Yaw)))).Normalize()
	right := forward.Cross(maths.V3(0, 1, 0)).Normalize()
	wish := forward.Scale(cmd.Forward).Add(right.Scale(cmd.Strafe))
	if wish.LengthSquared() > 1 {
		wish = wish.Normalize()
	}
	profile := p.Actor.Profile()
	old_support := p.Actor.SupportVelocity
	p.Actor.SupportVelocity = maths.Vec3{}
	var supported *ElevatorView
	for i := range p.Elevators {

		e := &p.Elevators[i]
		old := e.Point
		if e.State != 0 {
			e.Point = e.Point.Add(e.Velocity.Scale(dt))
		}
		if body_id, ok := p.elevatorBodies[e.ID]; ok == true {
			p.physicsWorld.SetBodyPosition(body_id, e.Point)
		}
		old_top := old.Y + e.Size.Y*0.5
		foot_inside := math.Abs(float64(p.Actor.Position.X-e.Point.X)) <= float64(e.Size.X*0.5+0.25) &&
			math.Abs(float64(p.Actor.Position.Z-e.Point.Z)) <= float64(e.Size.Z*0.5+0.25)
		if foot_inside && p.Actor.Grounded && math.Abs(float64(p.Actor.Position.Y-old_top)) <= 0.25 {

			p.Actor.Position = p.Actor.Position.Add(e.Point.Sub(old))
			supported = e

		}

	}
	if supported != nil {
		p.Actor.SupportVelocity = supported.Velocity
	} else if p.Actor.Grounded && old_support.LengthSquared() > 0 {

		p.Actor.Momentum = p.Actor.Momentum.Add(old_support)
		p.Actor.momentumClamp()

	}
	move_space := p.moveSpace
	if move_space == nil {
		move_space = p.World
	}
	stepActorMovement(move_space, &p.Actor, wish, cmd.Jump, false, dt)
	if p.Actor.Velocity.Y > 0 {

		p.Actor.SupportVelocity = maths.Vec3{}
		return

	}
	for i := range p.Elevators {

		e := &p.Elevators[i]
		top := e.Point.Y + e.Size.Y*0.5
		if math.Abs(float64(p.Actor.Position.X-e.Point.X)) > float64(e.Size.X*0.5+0.25) ||
			math.Abs(float64(p.Actor.Position.Z-e.Point.Z)) > float64(e.Size.Z*0.5+0.25) {
			continue
		}
		if p.Actor.Position.Y <= top+0.16 && p.Actor.Position.Y >= top-0.55 && p.Actor.Velocity.Y+p.Actor.Momentum.Y <= 0.5 {

			p.Actor.Position.Y = top
			p.Actor.Velocity.Y = 0
			p.Actor.Momentum.Y = 0
			p.Actor.Grounded = true
			p.Actor.SupportVelocity = e.Velocity
			_ = profile
			break

		}

	}

}

// Reconcile replaces the predicted state with an authoritative snapshot
// before pending, unacknowledged inputs are replayed.
func (p *Predictor) Reconcile(authoritative Actor) {

	if p == nil {
		return
	}
	p.Actor = authoritative

}
