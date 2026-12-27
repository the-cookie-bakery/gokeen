package components

import maths "gokeen/engine/mathematics"

// Transform stores current and previous world transforms for render
// interpolation between fixed simulation ticks.
type Transform struct {
	Value    maths.Transform
	Previous maths.Transform
}

// NewTransform creates a component from an initial transform.
func (t *Transform) Reset(value maths.Transform) {

	t.Value = value
	t.Previous = value

}

// Set updates the current transform while preserving the previous value.
func (t *Transform) Set(value maths.Transform) {

	t.Previous = t.Value
	t.Value = value

}

// Interpolated returns the transform between the previous and current tick.
func (t *Transform) Interpolated(alpha float32) maths.Transform {
	return t.Previous.Lerp(t.Value, alpha)
}
