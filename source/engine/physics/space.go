package physics

import maths "gokeen/engine/mathematics"

// Space is the common collision query surface shared by a static mesh and a
// full physics World.
type Space interface {
	Raycast(ray maths.Ray, max_dist float32) (Hit, bool)

	CapsuleContacts(capsule Capsule) []Contact

	MoveCapsule(capsule Capsule, delta maths.Vec3) (Capsule, bool)

	ResolveCapsule(capsule Capsule) (Capsule, bool)
}
