package vulkan

// PortalSurfaceSpec is one portal opening drawn in a view. ViewIndex >= 0
// samples that rendered destination view; -1 draws the shimmer fallback.
type PortalSurfaceSpec struct {
	Model     mathsMat4
	Tint      [4]float32
	ViewIndex int
}
