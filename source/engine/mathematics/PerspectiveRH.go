package maths

import "math"

// PerspectiveRH builds a right-handed perspective matrix producing Vulkan NDC
// (x right, y down, z in [0,1]).
func PerspectiveRH(fov_y_radians, aspect, near, far float32) Mat4 {

	if aspect <= 0 {
		aspect = 1
	}
	f := 1 / float32(math.Tan(float64(fov_y_radians)/2))
	nf := 1 / (near - far)
	return Mat4{
		f / aspect, 0, 0, 0,
		0, -f, 0, 0,
		0, 0, far * nf, -1,
		0, 0, near * far * nf, 0,
	}

}
