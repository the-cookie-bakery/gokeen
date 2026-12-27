package arena

// MaterialOrder returns the deterministic submesh order used for the arena
// meshes. The pack writer also sorts assets, so this order only affects the
// merged vertex/index layout.
func MaterialOrder() []Slot {

	out := make([]Slot, len(materialSpecs))
	for i, spec := range materialSpecs {
		out[i] = spec.slot
	}
	return out

}
