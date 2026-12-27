package fx

import "math"

func jitteredSpecks(x, y, scale, density float64, seed uint32) float64 {

	gx, gy := x*scale, y*scale
	ix, iy := math.Floor(gx), math.Floor(gy)
	fx, fy := gx-ix, gy-iy
	h := hash2(int(ix), int(iy), seed)
	if h >= density {
		// Jitter the speck within its cell so the spots are not grid-aligned.
		cx := 0.2 + 0.6*hash2(int(ix), int(iy), seed+11)
		cy := 0.2 + 0.6*hash2(int(ix), int(iy), seed+23)
		d := math.Hypot(fx-cx, fy-cy)
		rad := 0.10 + 0.09*hash2(int(ix), int(iy), seed+37)
		return smoothstep(rad*1.6, rad*0.4, d)

	} else {
		return 0
	}

}
