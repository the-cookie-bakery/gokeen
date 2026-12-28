// Package harness provides a model-neutral, transactional tool boundary for
// observing and changing a running world. It deliberately has no dependency on
// the game simulation, content schemas, renderer, or any model provider.
package harness

// Revision identifies one committed world state. Revisions are monotonic and
// only advance after a mutation has been applied successfully.
type Revision uint64
