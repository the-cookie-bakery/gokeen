package components

import maths "gokeen/engine/mathematics"

// CharacterBody stores movement capabilities and state for a character entity.
type CharacterBody struct {
	Kind           string
	Radius         float32
	Height         float32
	EyeHeight      float32
	HeadHeight     float32
	HeadRadius     float32
	MoveSpeed      float32
	Acceleration   float32
	AirControl     float32
	JumpSpeed      float32
	Gravity        float32
	AirDrag        float32
	GroundFriction float32
	MaxMomentum    float32
	Mass           float32
	MaxHealth      int
	RespawnTime    float32
	Grounded       bool
	Momentum       maths.Vec3
	Support        maths.Vec3
}
