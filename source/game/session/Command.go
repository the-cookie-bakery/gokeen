package session

import maths "gokeen/engine/mathematics"

// Command is one actor's input for a simulation tick. Humans provide it from
// input devices (or later from the network); bots fill the same structure from
// their AI. Yaw uses the engine convention: forward = (sin(yaw), 0, -cos(yaw)).
type Command struct {
	Forward float32
	Strafe  float32
	Yaw     float32
	Pitch   float32
	Jump    bool
	Dodge   bool
	Special bool
	Fire    bool
	Reload  bool
	// Climb is vertical pole movement (-1 down .. 1 up) while overlapping a
	// climbable pole tile.
	Climb float32
	// Optional camera crosshair ray for third-person aim convergence. When
	// HasAimRay is set, shots are traced from the actor eye toward the world
	// point under the camera crosshair instead of using the raw actor angles.
	HasAimRay    bool
	AimOrigin    maths.Vec3
	AimDirection maths.Vec3
}
