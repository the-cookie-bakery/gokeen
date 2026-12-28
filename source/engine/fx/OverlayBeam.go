package fx

import maths "gokeen/engine/mathematics"

// OverlayBeam is a persistent camera-facing beam emitted into the additive FX
// batch for as long as it remains in the current overlay set.
type OverlayBeam struct {
	Start, End maths.Vec3
	Width      float32
	Color      [4]float32
}
