package assets

import maths "gokeen/engine/mathematics"

type Vertex struct {
	Position    maths.Vec3
	Normal      maths.Vec3
	UV0         maths.Vec2
	UV1         maths.Vec2
	Color       [4]uint8
	BoneIndices [4]uint8
	BoneWeights [4]float32
}
