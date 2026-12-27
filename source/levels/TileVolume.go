package levels

import maths "gokeen/engine/mathematics"

// TileVolume is a world-space cell volume derived from a gameplay tile kind.
type TileVolume struct {
	ID  string
	Min maths.Vec3
	Max maths.Vec3
}
