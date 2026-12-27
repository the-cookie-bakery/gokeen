package render

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// Mesh is a renderable mesh resource.
type Mesh struct {
	ID        MeshID
	Name      string
	Bounds    maths.AxisAlignedBoundingBox
	Vertices  []Vertex
	Indices   []uint32
	Submeshes []Submesh
	Skeleton  animations.SkeletonID
}
