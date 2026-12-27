package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"

type editorEntityInfo struct {
	Display string
	// Shape is the coarse silhouette/category used for sorting and labels.
	Shape string
	// SizeLabel is the human-readable footprint/size shown in the sidebar.
	SizeLabel string
	// Footprint is the ghost preview box size in grid units/metres. A zero
	// component means that axis is drawn as a point marker rather than a box.
	Footprint maths.Vec3
	Color     ui.Color
	// SortVolume is the numeric footprint volume; kept explicit so sorting by
	// size stays stable even for point-like markers.
	SortVolume float32
}
