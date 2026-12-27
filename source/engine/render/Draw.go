package render

import maths "gokeen/engine/mathematics"

// Draw binds one mesh geometry range to a material and transform.
type Draw struct {
	Mesh       MeshID
	Material   MaterialID
	IndexStart uint32
	IndexCount uint32
	Model      maths.Mat4
}
