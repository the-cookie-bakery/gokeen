package components

// Spawned marks an entity created at runtime by a script or replication.
type Spawned struct {
	Prefab     string
	Properties []byte
}
