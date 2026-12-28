package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"

func appendVisionVertex(dst []fx.Vertex, p maths.Vec3, uv [2]float32, col [4]float32) []fx.Vertex {

	return append(dst, fx.Vertex{
		Pos: [3]float32{p.X, p.Y, p.Z}, UV: uv, Color: col, Params: [2]float32{0, .06},
	})

}
