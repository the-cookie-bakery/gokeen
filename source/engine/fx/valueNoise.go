package fx

import "math"

func valueNoise(x, y float64, seed uint32) float64 {
	// Smooth value noise over a coarse grid.
	ix, iy := math.Floor(x), math.Floor(y)
	fx, fy := x-ix, y-iy
	fx = fx * fx * (3 - 2*fx)
	fy = fy * fy * (3 - 2*fy)
	a := hash2(int(ix), int(iy), seed)
	b := hash2(int(ix)+1, int(iy), seed)
	c := hash2(int(ix), int(iy)+1, seed)
	d := hash2(int(ix)+1, int(iy)+1, seed)
	return (a*(1-fx)+b*fx)*(1-fy) + (c*(1-fx)+d*fx)*fy

}
