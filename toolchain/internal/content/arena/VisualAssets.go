package arena

// VisualAssets returns the deterministic list of arena visual assets.
func VisualAssets() []VisualAsset {
	return append([]VisualAsset(nil), visualAssets...)
}
