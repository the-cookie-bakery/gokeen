package fx

import maths "gokeen/engine/mathematics"

func appendQuad(dst []Vertex, a, b, c, d maths.Vec3, u0, v0, u1, v1 float32, col [4]float32, params [2]float32) []Vertex {

	uv_a := [2]float32{u0, v0}
	uv_b := [2]float32{u1, v0}
	uv_c := [2]float32{u1, v1}
	uv_d := [2]float32{u0, v1}
	return append(dst,
		Vertex{[3]float32{a.X, a.Y, a.Z}, uv_a, col, params},
		Vertex{[3]float32{b.X, b.Y, b.Z}, uv_b, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uv_c, col, params},
		Vertex{[3]float32{a.X, a.Y, a.Z}, uv_a, col, params},
		Vertex{[3]float32{c.X, c.Y, c.Z}, uv_c, col, params},
		Vertex{[3]float32{d.X, d.Y, d.Z}, uv_d, col, params},
	)

}
