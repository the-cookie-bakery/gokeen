package assets

// StyleLight maps a semantic light type (warm/cool/alien) to the materials used
// by hidden and visible light tiles for a style.
type StyleLight struct {
	HiddenMaterial  MaterialID `json:"hidden_material,omitempty"`
	VisibleMaterial MaterialID `json:"visible_material,omitempty"`
}
