package elderagent

// ExpansionConfig controls the deterministic test-level world builder. It uses
// only public harness reads and write requests like any other brain.
type ExpansionConfig struct {
	Seed     int64
	Interval float32
}

type requestKind uint8

const (
	requestUnknown requestKind = iota
	requestBridge
	requestIsland
	requestDecorate
)

type weightedTileKind struct {
	kind   string
	weight int
}

var decorationTileWeights = []weightedTileKind{
	{"floor", 18}, {"platform", 18}, {"high", 6}, {"cover", 5}, {"wall", 4}, {"tunnel", 3},
}
