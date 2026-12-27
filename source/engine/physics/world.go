package physics

import "math"
import maths "gokeen/engine/mathematics"

// World combines a static triangle collision mesh with dynamic, kinematic,
// and trigger bodies. It is the reusable collision boundary used by gameplay
// systems and the level editor.
type World struct {
	static *Mesh
	bodies map[BodyID]*Body
	order  []BodyID
	nextID BodyID
}

// NewWorld creates a physics world around an optional static mesh.
func NewWorld(static *Mesh) *World {
	return &World{
		static: static,
		bodies: make(map[BodyID]*Body),
		nextID: 1,
	}
}

// Static returns the static collision mesh.
func (w *World) Static() *Mesh {
	if w == nil {

		return nil
	}

	return w.static
}

// AddBody inserts a body and returns its assigned ID.
func (w *World) AddBody(body Body) BodyID {
	if body.ID == 0 {

		body.ID = w.nextID
		w.nextID++
	}

	if body.ID >= w.nextID {

		w.nextID = body.ID + 1
	}

	if body.Enabled == false && body.Motion != 0 {

		body.Enabled = true
	}

	if body.Layer == 0 {

		body.Layer = 1
	}

	stored := body
	w.bodies[body.ID] = &stored
	w.order = append(w.order, body.ID)
	return body.ID
}

// RemoveBody removes a body.
func (w *World) RemoveBody(id BodyID) {
	if _, ok := w.bodies[id]; ok == false {

		return
	}

	delete(w.bodies, id)
	for i, candidate := range w.order {
		if candidate == id {

			w.order = append(w.order[:i], w.order[i+1:]...)
			break
		}
	}
}

// Body returns the body with the supplied ID.
func (w *World) Body(id BodyID) *Body {
	if w == nil {

		return nil
	}

	return w.bodies[id]
}

// Bodies returns bodies in deterministic insertion order.
func (w *World) Bodies() []*Body {
	if w == nil {

		return nil
	}

	out := make([]*Body, 0, len(w.order))
	for _, id := range w.order {
		if body, ok := w.bodies[id]; ok == true {

			out = append(out, body)
		}
	}

	return out
}

// Raycast traces the nearest hit against all geometry and solid bodies.
func (w *World) Raycast(ray maths.Ray, max_dist float32) (Hit, bool) {
	return w.RaycastFiltered(ray, max_dist, 0)
}

// RaycastFiltered traces the nearest hit matching the layer mask. A zero
// layer mask matches every body.
func (w *World) RaycastFiltered(ray maths.Ray, max_dist float32, layer uint32) (Hit, bool) {
	if w == nil {

		return Hit{}, false
	}

	best := Hit{Distance: max_dist}
	found := false
	if w.static != nil {

		if hit, ok := w.static.Raycast(ray, max_dist); ok == true {

			best = hit
			found = true
		}
	}

	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false || body.Motion == MotionTrigger {

			continue
		}

		if layer != 0 && body.Layer&layer == 0 {

			continue
		}

		if hit, ok := raycastBody(ray, body, best.Distance); ok == true {

			best = hit
			found = true
		}
	}

	return best, found
}

// OverlapBodies returns body IDs near center within radius.
func (w *World) OverlapBodies(center maths.Vec3, radius float32, layer uint32) []BodyID {
	if w == nil {

		return nil
	}

	var out []BodyID
	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false {

			continue
		}

		if layer != 0 && body.Layer&layer == 0 {

			continue
		}

		if distanceToBody(center, body) <= radius {

			out = append(out, id)
		}
	}

	return out
}

// OverlapTriggersPoint returns trigger bodies containing a world point.
func (w *World) OverlapTriggersPoint(point maths.Vec3, layer uint32) []BodyID {
	if w == nil {

		return nil
	}

	var out []BodyID
	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false || body.Motion != MotionTrigger {

			continue
		}

		if layer != 0 && body.Layer&layer == 0 {

			continue
		}

		if distanceToBody(point, body) <= 1e-4 {

			out = append(out, id)
		}
	}

	return out
}

// OverlapTriggers returns trigger bodies overlapping the capsule.
func (w *World) OverlapTriggers(capsule Capsule, layer uint32) []BodyID {
	if w == nil {

		return nil
	}

	var out []BodyID
	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false || body.Motion != MotionTrigger {

			continue
		}

		if layer != 0 && body.Layer&layer == 0 {

			continue
		}

		if bodyOverlapsCapsule(body, capsule) == true {

			out = append(out, id)
		}
	}

	return out
}

// CapsuleContacts gathers contacts against static geometry and solid bodies.
func (w *World) CapsuleContacts(capsule Capsule) []Contact {
	return w.CapsuleContactsFiltered(capsule, 0)
}

// CapsuleContactsFiltered gathers contacts matching layer_mask. A zero mask
// includes every solid body.
func (w *World) CapsuleContactsFiltered(capsule Capsule, layer_mask uint32) []Contact {
	if w == nil {

		return nil
	}

	var out []Contact
	if w.static != nil {

		out = append(out, w.static.CapsuleContacts(capsule)...)
	}

	for _, id := range w.order {
		body := w.bodies[id]
		if body == nil || body.Enabled == false || body.Motion == MotionTrigger {

			continue
		}

		if layer_mask != 0 && body.Layer&layer_mask == 0 {

			continue
		}

		if contact, ok := capsuleBodyContact(capsule, body); ok == true {

			out = append(out, contact)
		}
	}

	return out
}

// MoveCapsule moves a capsule through the world with conservative substeps and
// iterative depenetration. Velocity response remains the caller's concern.
func (w *World) MoveCapsule(capsule Capsule, delta maths.Vec3) (Capsule, bool) {
	return w.MoveCapsuleFiltered(capsule, delta, 0)
}

// MoveCapsuleFiltered moves a capsule against bodies matching layer_mask.
func (w *World) MoveCapsuleFiltered(capsule Capsule, delta maths.Vec3, layer_mask uint32) (Capsule, bool) {
	length := delta.Length()
	if length <= maths.Epsilon {

		return capsule, false
	}

	step_size := capsule.Radius * 0.5
	if step_size < 0.02 {

		step_size = 0.02
	}

	steps := int(math.Ceil(float64(length / step_size)))
	if steps < 1 {

		steps = 1
	}

	if steps > 64 {

		steps = 64
	}

	step := delta.Scale(1 / float32(steps))
	collided := false
	for i := 0; i < steps; i++ {

		capsule = capsule.Translated(step)
		var hit bool
		capsule, hit = w.ResolveCapsuleFiltered(capsule, layer_mask)
		collided = collided || hit
	}

	return capsule, collided
}

// ResolveCapsule pushes a capsule out of static geometry and solid bodies.
func (w *World) ResolveCapsule(capsule Capsule) (Capsule, bool) {
	return w.ResolveCapsuleFiltered(capsule, 0)
}

// ResolveCapsuleFiltered pushes a capsule out of bodies matching layer_mask.
func (w *World) ResolveCapsuleFiltered(capsule Capsule, layer_mask uint32) (Capsule, bool) {
	if w == nil {

		return capsule, false
	}

	collided := false
	for iteration := 0; iteration < 4; iteration++ {
		contacts := w.CapsuleContactsFiltered(capsule, layer_mask)
		if len(contacts) == 0 {

			break
		}

		collided = true
		var push maths.Vec3
		for _, contact := range contacts {

			push = push.Add(contact.Normal.Scale(contact.Depth))
		}

		if push.LengthSquared() <= maths.Epsilon {

			break
		}

		capsule = capsule.Translated(push)
	}

	return capsule, collided
}

// SetBodyPosition updates a body's transform and returns its displacement.
func (w *World) SetBodyPosition(id BodyID, position maths.Vec3) maths.Vec3 {
	body := w.Body(id)
	if body == nil {

		return maths.Vec3{}
	}

	delta := position.Sub(body.Position)
	body.Position = position
	return delta
}

// SetStatic replaces the static collision mesh used by the world. Existing
// bodies remain bound and continue to collide against the new geometry.
func (w *World) SetStatic(mesh *Mesh) {
	if w == nil {

		return
	}

	w.static = mesh
}
