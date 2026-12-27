package physics

import maths "gokeen/engine/mathematics"

// filteredSpace adapts a World to the Space interface with a fixed layer mask.
type filteredSpace struct {
	world      *World
	layer_mask uint32
}

// FilteredSpace returns a collision query view limited to layer_mask.
func (w *World) FilteredSpace(layer_mask uint32) Space {
	return &filteredSpace{world: w, layer_mask: layer_mask}
}

// Raycast traces against static geometry and matching bodies.
func (s *filteredSpace) Raycast(ray maths.Ray, max_dist float32) (Hit, bool) {
	return s.world.RaycastFiltered(ray, max_dist, s.layer_mask)
}

// CapsuleContacts gathers capsule contacts matching the mask.
func (s *filteredSpace) CapsuleContacts(capsule Capsule) []Contact {
	return s.world.CapsuleContactsFiltered(capsule, s.layer_mask)
}

// MoveCapsule moves a capsule against matching bodies.
func (s *filteredSpace) MoveCapsule(capsule Capsule, delta maths.Vec3) (Capsule, bool) {
	return s.world.MoveCapsuleFiltered(capsule, delta, s.layer_mask)
}

// ResolveCapsule resolves capsule penetration against matching bodies.
func (s *filteredSpace) ResolveCapsule(capsule Capsule) (Capsule, bool) {
	return s.world.ResolveCapsuleFiltered(capsule, s.layer_mask)
}
