package session

type Profile struct {
	Kind            ActorKind
	Radius          float32
	Height          float32
	EyeHeight       float32
	MoveSpeed       float32
	Acceleration    float32
	AirControl      float32
	JumpSpeed       float32
	DodgeDistance   float32
	DodgeDuration   float32
	DodgeProtection float32
	DodgeCooldown   float32
	Gravity         float32
	// AirDrag is the exponential decay rate of inherited momentum in air.
	// GroundFriction is the linear deceleration of inherited momentum on ground.
	AirDrag        float32
	GroundFriction float32
	MaxMomentum    float32
	Mass           float32
	MaxHealth      int
	HeadHeight     float32
	HeadRadius     float32
	RespawnTime    float32
	// ModelScale, ModelOffsetY, and ModelOffsetZ are presentation hints for
	// runtimes that render the legacy meshes. They are deliberately kept out of
	// collision and weapon logic.
	ModelScale   float32
	ModelOffsetY float32
	ModelOffsetZ float32
}
