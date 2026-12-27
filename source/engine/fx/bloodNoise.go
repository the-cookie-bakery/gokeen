package fx

import "math"

func bloodNoise(x, y, scale float64, seed uint32) float64 {

	ix, iy := int(math.Floor(x*scale)), int(math.Floor(y*scale))
	fx, fy := x*scale-float64(ix), y*scale-float64(iy)
	smooth := func(t float64) float64 { return t * t * (3 - 2*t) }
	a := hash2(ix, iy, seed)
	b := hash2(ix+1, iy, seed)
	c := hash2(ix, iy+1, seed)
	d := hash2(ix+1, iy+1, seed)
	u, v := smooth(fx), smooth(fy)
	return a + (b-a)*u + (c-a)*v + (a-b-c+d)*u*v

}
