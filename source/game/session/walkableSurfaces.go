package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "sort"

func walkableSurfaces(world *physics.Mesh, x, z, min_y, max_y float32) []float32 {

	var out []float32
	origin_y := max_y
	for iter := 0; iter < 10 && origin_y > min_y; iter++ {

		hit, ok := world.Raycast(maths.NewRay(mathsV3(x, origin_y, z), mathsV3(0, -1, 0)), origin_y-min_y+0.1)
		if ok == false {
			break
		}
		y := hit.Point.Y
		if hit.Normal.Y > 0.6 && y >= min_y && y <= navMaxWalkY {
			out = append(out, y)
		}
		origin_y = y - 0.05

	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	dedup := out[:0]
	for _, y := range out {
		if len(dedup) == 0 || absf(y-dedup[len(dedup)-1]) > 0.1 {
			dedup = append(dedup, y)
		}
	}
	return dedup

}
