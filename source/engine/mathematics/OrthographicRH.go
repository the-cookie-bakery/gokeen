package maths

func OrthographicRH(left, right, bottom, top, near, far float32) Mat4 {

	rl := 1 / (right - left)
	tb := 1 / (top - bottom)
	fn := 1 / (far - near)
	// View space looks down -Z, so negate Z to map [-near, -far] to [0, 1].
	// Vulkan NDC has Y down, so the Y axis is also negated to match
	// PerspectiveRH.
	return Mat4{
		2 * rl, 0, 0, 0,
		0, -2 * tb, 0, 0,
		0, 0, -fn, 0,
		-(right + left) * rl, (top + bottom) * tb, -near * fn, 1,
	}

}
