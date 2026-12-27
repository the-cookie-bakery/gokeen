package vulkan

// PortalViewFX carries view-dependent FX geometry for a destination view.
type PortalViewFX struct {
	Additive []fxVertex
	Alpha    []fxVertex
	Blood    []fxBloodVertex
}
