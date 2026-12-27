package camera

// Rig produces a camera state for one viewer. Concrete first-person and
// third-person rigs live in game/camera and implement this interface.
type Rig interface {
	Mode() Mode

	Sample(dt float32) State
}
