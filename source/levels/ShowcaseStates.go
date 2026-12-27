package levels

// ShowcaseStates returns the selectable animation states for a showcase kind.
func ShowcaseStates(kind string) []string {
	return AssetAnimationStates(kind)
}
