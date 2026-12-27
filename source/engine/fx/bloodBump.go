package fx

import "math"

func bloodBump(x, y float64, b bloodBlob) float64 {

	dx, dy := x-b.x, y-b.y
	c, s := math.Cos(b.rot), math.Sin(b.rot)
	u := (dx*c + dy*s) / b.rx
	v := (-dx*s + dy*c) / b.ry
	q := u*u + v*v
	if q <= 9 {
		return math.Exp(-q * 1.35)
	} else {
		return 0
	}

}
