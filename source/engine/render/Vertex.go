package render

import maths "gokeen/engine/mathematics"

// Vertex is the engine-neutral static mesh vertex layout (64 bytes).
type Vertex struct {
	Position    maths.Vec3
	Normal      maths.Vec3
	UV0         maths.Vec2
	UV1         maths.Vec2
	Color       [4]uint8
	BoneIndices [4]uint8
	BoneWeights [4]float32
}
