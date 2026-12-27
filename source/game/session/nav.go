package session

const (
	navCellSize = float32(1.0)
	navMaxStep  = float32(0.7)
	navMaxWalkY = float32(5.5)
	// A capsule's rounded bottom touches a ramp before its centre reaches the
	// ramp surface. Lift the clearance test slightly so large profiles (Garg)
	// are not rejected on every sloped cell while walls still reject them.
	navClearanceLift = float32(0.2)
)
