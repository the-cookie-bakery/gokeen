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

// SmoothStep applies a smooth ease-in/out to a 0..1 fade weight.
func SmoothStep(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	return t * t * (3 - 2*t)
}

// BoneIndex finds a bone by name in a skeleton, returning -1 when missing.
func BoneIndex(skeleton *Skeleton, name string) int {
	if skeleton == nil {
		return -1
	}
	for i, b := range skeleton.Bones {
		if b.Name == name {
			return i
		}
	}
	return -1
}

// OffsetBoneRotation layers a local-space rotation delta onto a bone.
func OffsetBoneRotation(local []maths.Transform, bone int, delta maths.Quat, weight float32) {
	if bone < 0 || bone >= len(local) || weight <= 0 {
		return
	}
	if weight > 1 {
		weight = 1
	}
	q := maths.QIdentity().Slerp(delta, weight)
	local[bone].Rotation = local[bone].Rotation.Mul(q).Normalize()
}
