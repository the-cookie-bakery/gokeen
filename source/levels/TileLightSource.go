package levels

import maths "gokeen/engine/mathematics"

type TileLightSource struct {
	ID       string
	Position maths.Vec3
	Light    TileLightConfig
}
