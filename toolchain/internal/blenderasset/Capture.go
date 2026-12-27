package blenderasset

// Capture is the temporary data produced by the Blender extractor. It is
// never written into the repository or loaded by the game.
type Capture struct {
	BlenderVersion string                     `json:"blender_version"`
	Asset          string                     `json:"asset"`
	ManifestRaw    string                     `json:"manifest_raw,omitempty"`
	ManifestFound  bool                       `json:"manifest_found"`
	Audit          Audit                      `json:"audit"`
	Meshes         []CaptureMesh              `json:"meshes"`
	Armature       *CaptureArmature           `json:"armature,omitempty"`
	Clips          []CaptureClip              `json:"clips,omitempty"`
	Materials      map[string]CaptureMaterial `json:"materials"`
	Images         map[string]CaptureImage    `json:"images"`
}
