package arena

import "gokeen/assets"

// VisualAsset describes one editable arena visual source. Each asset is
// compiled into its own pack mesh and exported to its own source directory.
type VisualAsset struct {
	Name     string
	Dir      string
	Category string
	MeshID   assets.MeshID
	slot     Slot
}
