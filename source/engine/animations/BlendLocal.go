package animations

import maths "gokeen/engine/mathematics"

// BlendLocal blends two local-space skeleton poses. t=0 returns a, t=1 returns
// b. Positions and scales interpolate linearly and rotations use shortest-path
// slerp. Length mismatches fall back to a and b per bone.
func BlendLocal(a, b []maths.Transform, t float32) []maths.Transform {

	if t <= 0 {

		out := make([]maths.Transform, len(a))
		copy(out, a)
		return out

	}
	if t >= 1 {

		out := make([]maths.Transform, len(b))
		copy(out, b)
		return out

	}
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	out := make([]maths.Transform, n)
	for i := 0; i < n; i++ {

		var ta, tb maths.Transform
		if i < len(a) {
			ta = a[i]
		} else if len(b) > 0 {
			ta = b[i]
		}
		if i < len(b) {
			tb = b[i]
		} else if len(a) > 0 {
			tb = a[i]
		}
		out[i] = maths.Transform{
			Position: ta.Position.Lerp(tb.Position, t),
			Rotation: ta.Rotation.Slerp(tb.Rotation, t),
			Scale:    ta.Scale.Lerp(tb.Scale, t),
		}

	}
	return out

}
