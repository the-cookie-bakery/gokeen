package harness

// CommitResult is returned by a backend after all operations have landed.
// Revision must be greater than the revision the transaction was prepared at.
type CommitResult struct {
	Revision Revision
	Applied  []Applied
}
