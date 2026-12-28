package fx

import "math"

func cellMask(cell uint8, x, y float64) float64 {
	// x,y are in [-1,1] within the cell.
	r := math.Hypot(x, y)
	switch cell {

	case CellGlow:
		return math.Exp(-r * r * 5.5)

	case CellSpark:
		return math.Exp(-(x*x*24 + y*y*2.2))

	case CellFlame:
		t := (y + 1) * .5
		x += .15 * math.Sin(10*t) * t
		width := .72 * math.Pow(1-t, .74)
		return smoothstep(0, .28, t) * smoothstep(width+.04, 0, math.Abs(x))

	case CellIceShard:
		edge := math.Abs(x+.19*y)*2.1 + math.Abs(y)
		return smoothstep(.96, .81, edge) * (.72 + .28*smoothstep(-.04, .04, x+.19*y))

	case CellRing:
		return math.Exp(-math.Pow((r-0.62)/0.075, 2))

	case CellSmoke, CellDust, CellMist:
		seed := uint32(cell)*17 + 3
		n := hash2(int(x*8)+20, int(y*8)+20, seed) * 0.0
		_ = n
		blobs := 0.0
		for i := 0; i < 7; i++ {

			ang := float64(i) * 2.39996
			off := 0.18 + 0.35*hash2(i, 3, seed)
			cx, cy := math.Cos(ang)*off, math.Sin(ang)*off
			rad := 0.32 + 0.25*hash2(i, 7, seed)
			blobs += math.Exp(-(math.Pow(x-cx, 2) + math.Pow(y-cy, 2)) / (rad * rad * 0.8))

		}
		mask := 1 - math.Exp(-blobs*0.85)
		edge := smoothstep(0.98, 0.55, r)
		jitter := 0.78 + 0.22*hash2(int((x+1)*17), int((y+1)*17), seed)
		return mask * edge * jitter

	case CellDroplet:
		return smoothstep(0.75, 0.35, math.Hypot(x*1.5, (y-0.05)*1.1))

	case CellSplat1, CellSplat2, CellSplat3, CellSplat4:
		seed := uint32(cell-CellSplat1) * 131
		ang := math.Atan2(y, x)
		radius := 0.30 + 0.24*math.Abs(math.Sin(ang*3+float64(seed%7))) + 0.14*math.Abs(math.Sin(ang*7+float64(seed%5)))
		mask := smoothstep(radius+0.06, radius-0.09, r)
		// Satellite droplets.
		for i := 0; i < 9; i++ {

			a := float64(i)*2.39996 + float64(seed%11)
			d := 0.42 + 0.42*hash2(i, 1, seed)
			cx, cy := math.Cos(a)*d, math.Sin(a)*d
			sr := 0.045 + 0.035*hash2(i, 2, seed)
			m := smoothstep(sr, sr*0.3, math.Hypot(x-cx, y-cy))
			if m > mask {
				mask = m
			}

		}
		return mask

	case CellScorch:
		seed := uint32(4)
		ang := math.Atan2(y, x)
		radius := 0.55 + 0.12*math.Sin(ang*5+1.2) + 0.06*math.Sin(ang*11+0.4)
		inner := smoothstep(radius, radius*0.45, r)
		jitter := 0.55 + 0.45*hash2(int((x+1)*13), int((y+1)*13), seed)
		return inner * jitter * 0.9

	case CellMuzzle:
		ang := math.Atan2(y, x)
		spikes := math.Pow(math.Abs(math.Cos(ang*3.5)), 5)
		core := math.Exp(-r * r * 12)
		rays := spikes * math.Exp(-r*4.5)
		return math.Min(1, core*1.2+rays*0.9)

	case CellBeam:
		// Narrow bright channel across U, soft fade across V, with soft ends.
		across := math.Exp(-(x * x) / 0.045)
		ends := smoothstep(1.0, 0.74, math.Abs(y))
		return across * ends

	case CellFlash:
		ang := math.Atan2(y, x)
		spikes := math.Pow(math.Abs(math.Cos(ang*2.0)), 10)
		return math.Min(1, math.Exp(-r*r*7)*1.2+spikes*math.Exp(-r*3)*0.7)

	case CellGib:
		ang := math.Atan2(y, x)
		radius := 0.55 + 0.16*math.Sin(ang*4+0.5) + 0.1*math.Sin(ang*7+2)
		return smoothstep(radius+0.06, radius-0.08, r)

	case CellMetalPit:
		ang := math.Atan2(y, x)
		ring := math.Exp(-math.Pow((r-0.36-0.05*math.Sin(ang*7))/0.06, 2))
		core := smoothstep(0.34, 0.05, r)
		jitter := 0.6 + 0.4*hash2(int((x+1)*19), int((y+1)*19), 71)
		return math.Min(1, (ring*0.8+core*0.55)*jitter)

	case CellEmber:
		return math.Exp(-r * r * 11.0)

	case CellShockwave:
		ang := math.Atan2(y, x)
		radius := 0.72 + 0.05*math.Sin(ang*9)
		return math.Exp(-math.Pow((r-radius)/0.045, 2))

	case CellTelegraph:
		ang := math.Atan2(y, x)
		outer := math.Exp(-math.Pow((r-0.72)/0.055, 2))
		inner := math.Exp(-math.Pow((r-0.42)/0.04, 2)) * 0.55
		dash := smoothstep(-0.1, 0.25, math.Cos(ang*12))
		return math.Min(1, (outer+inner)*dash)

	case CellAcid:
		seed := uint32(29)
		ang := math.Atan2(y, x)
		radius := 0.34 + 0.2*math.Abs(math.Sin(ang*4+1.3)) + 0.1*math.Abs(math.Sin(ang*9))
		mask := smoothstep(radius+0.06, radius-0.08, r)
		for i := 0; i < 7; i++ {

			a := float64(i)*2.39996 + 0.7
			d := 0.45 + 0.35*hash2(i, 5, seed)
			cx, cy := math.Cos(a)*d, math.Sin(a)*d
			sr := 0.05 + 0.04*hash2(i, 6, seed)
			m := smoothstep(sr, sr*0.3, math.Hypot(x-cx, y-cy))
			if m > mask {
				mask = m
			}

		}
		return mask

	case CellWisp:
		return math.Exp(-(x*x*7.0 + y*y*1.4)) * smoothstep(1.0, 0.55, r)

	case CellDebris:
		// Angular chip polygon.
		ang := math.Atan2(y, x)
		radius := 0.34 + 0.14*math.Cos(ang*3+0.4) + 0.08*math.Sin(ang*5)
		return smoothstep(radius+0.04, radius-0.04, r)

	case CellSlash:
		// Curved crescent slash.
		ang := math.Atan2(y, x)
		arc := math.Exp(-math.Pow((r-0.62)/0.085, 2))
		span := smoothstep(0.95, 0.2, math.Abs(ang-0.55))
		return math.Min(1, arc*span*1.2)

	case CellLaserFloorA, CellLaserFloorB, CellLaserMetalA, CellLaserMetalB:
		a, _, _, _ := laserBurnSample(cell, x, y)
		return a

	case CellFlat:
		return 1

	default:
		return 0

	}

}
