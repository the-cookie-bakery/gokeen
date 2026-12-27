package physics

// Collision layer bit masks used by predefined world bodies.
const (
	LayerWorld     uint32 = 1
	LayerTrigger   uint32 = 2
	LayerKinematic uint32 = 4
	LayerActor     uint32 = 8
)
