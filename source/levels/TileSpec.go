package levels

// TileSpec is one grid-aligned tile. Position is the minimum grid corner of a
// 1x1x1 cell; rotatable ramp tiles use Rotation.Y in 90 degree steps. Light
// tiles can share a cell with a solid tile.
type TileSpec struct {
	ID       string           `json:"id"`
	Kind     string           `json:"kind"`
	Variant  string           `json:"variant,omitempty"`
	Position Vec3             `json:"position"`
	Rotation Euler            `json:"rotation"`
	Light    *TileLightConfig `json:"light,omitempty"`
}
