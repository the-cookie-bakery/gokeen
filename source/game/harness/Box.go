package gameharness

import "gokeen/harness"
import "gokeen/levels"

// Box is an inclusive axis-aligned region in world coordinates.
type Box struct {
	Min [3]float32 `json:"min"`
	Max [3]float32 `json:"max"`
}

// Contains reports whether point lies inside the box.
func (b Box) Contains(point levels.Vec3) bool {
	return point[0] >= b.Min[0] && point[0] <= b.Max[0] &&
		point[1] >= b.Min[1] && point[1] <= b.Max[1] &&
		point[2] >= b.Min[2] && point[2] <= b.Max[2]
}

// Defaults used when budgets omit a limit.
const (
	DefaultMaxOwned    = 64
	DefaultMaxTiles    = 48
	DefaultMaxItems    = 16
	DefaultMaxEntities = 8
)

var defaultTileKinds = []string{"floor", "wall", "high", "cover", "tunnel", "ramp", "platform", "pole"}
var defaultItems = []string{"pizza", "battery", "soda", "chocolate", "teddy"}

// ownedObject is one overlay addition. baseHandle is empty for additions.
type ownedObject struct {
	Handle        string
	OperationID   string
	Kind          string
	Type          string
	Variant       string
	Position      levels.Vec3
	Rotation      levels.Euler
	Item          string
	ShowcaseKind  string
	ShowcaseState string
	Style         string
	Owner         harness.PrincipalID
	Transaction   string
}
