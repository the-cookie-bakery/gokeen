package vulkan

// PortalViewSpec is one virtual destination camera and the portal surfaces
// visible from it. Views are supplied children-first so nested views can be
// sampled in the same frame.
type PortalViewSpec struct {
	ViewProjection mathsMat4
	CameraPosition mathsVec3
	Near, Far      float32
	// ClipPlane keeps geometry in front of the destination gateway.
	ClipPlane [4]float32
	Surfaces  []PortalSurfaceSpec
}
