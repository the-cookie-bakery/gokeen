package physics

// Motion describes how a body is moved and resolved.
type Motion uint8

const (
	MotionStatic Motion = iota + 1
	MotionKinematic
	MotionDynamic
	MotionTrigger
)
