package world

// PatchResult counts entities changed by ApplyPatch.
type PatchResult struct {
	Added   int
	Moved   int
	Updated int
	Removed int
}
