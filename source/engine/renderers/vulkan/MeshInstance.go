package vulkan

type MeshInstance struct {
	draws      []drawItem
	overlay    bool
	portalOnly bool
}

// SetPortalOnly hides the instance in the main view while still rendering it
// inside portal views (used for the local first-person body/gun reflection).
func (m *MeshInstance) SetPortalOnly(is_portal_only bool) {
	if m != nil {
		m.portalOnly = is_portal_only
	}
}

// SetOverlay draws this instance after opaque geometry with depth testing
// disabled, so it is never clipped by nearby world geometry (viewmodels).
func (m *MeshInstance) SetOverlay(is_overlay bool) {
	if m != nil {
		m.overlay = is_overlay
	}
}

func (m *MeshInstance) SetTransform(model mathsMat4) {

	if m == nil {
		return
	}
	for i := range m.draws {
		m.draws[i].model = model
	}

}

// SetFlash sets a per-instance hit flash amount in [0,1].
func (m *MeshInstance) SetFlash(flash float32) {

	if m == nil {
		return
	}
	for i := range m.draws {
		m.draws[i].flash = flash
	}

}
