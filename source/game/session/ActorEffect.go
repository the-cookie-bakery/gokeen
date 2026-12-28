package session

const (
	EffectBurn uint8 = iota + 1
	EffectFrozen
	EffectBite
)

const (
	FreezeLock      = 2
	FreezeTimeout   = 5
	BreakoutPresses = 5
)

// ActorEffect survives death so snapshots can reconstruct the effect even
// when the contact event was missed.
type ActorEffect struct {
	TileIndex uint32
	Kind      uint8
	Age       float32
	Cracks    uint8
}
