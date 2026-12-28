package harness

// CommitFunc applies a prepared batch. Backends must either apply every
// operation or none. Revision is the backend's current revision at commit.
type CommitFunc func() (CommitResult, error)
