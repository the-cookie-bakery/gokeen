package ecs

// makeEntityID encodes an index and generation into an EntityID.
func makeEntityID(index, generation uint32) EntityID {
	return EntityID(uint64(index)<<32 | uint64(generation))
}
