package assets

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

type Mesh struct {
	ID        MeshID
	Name      string
	Bounds    maths.AxisAlignedBoundingBox
	Vertices  []Vertex
	Indices   []uint32
	Submeshes []Submesh
	Skeleton  animations.SkeletonID
}
