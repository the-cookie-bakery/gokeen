package render

// Submesh is a contiguous index range bound to one material.
type Submesh struct {
	Material   MaterialID
	IndexStart uint32
	IndexCount uint32
}
