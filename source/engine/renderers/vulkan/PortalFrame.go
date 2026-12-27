package vulkan

// PortalFrame describes the main view's portal surfaces and all recursive
// destination views for the current frame.
type PortalFrame struct {
	Main  []PortalSurfaceSpec
	Views []PortalViewSpec
}
