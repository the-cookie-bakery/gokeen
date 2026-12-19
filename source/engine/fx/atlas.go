// Package fx contains a small CPU particle/decal/beam system and the
// procedural sprite atlas used for combat and environmental effects.
package fx

import "math"

const (
	AtlasSize  = 512
	AtlasCols  = 8
	AtlasRows  = 8
	CellPixels = AtlasSize / AtlasCols
)

// Atlas cell indices.
const (
	CellGlow uint8 = iota
	CellSpark
	CellRing
	CellSmoke
	CellDust
	CellDroplet
	CellSplat1
	CellSplat2
	CellSplat3
	CellSplat4
	CellScorch
	CellMuzzle
	CellBeam
	CellFlash
	CellMist
	CellGib
	CellMetalPit
	CellEmber
	CellShockwave
	CellTelegraph
	CellAcid
	CellWisp
	CellDebris
	CellSlash
	CellLaserFloorA
	CellLaserFloorB
	CellLaserMetalA
	CellLaserMetalB
)

// Vertex is a world-space FX vertex consumed by the additive/alpha FX
// pipelines. Layout matches Vulkan vertex attributes (stride 44).
type Vertex struct {
	Pos    [3]float32
	UV     [2]float32
	Color  [4]float32
	Params [2]float32 // x = soft-particle distance in metres, y = depth tolerance
}

func hash2(x, y int, seed uint32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + seed*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)
}

func smoothstep(a, b, x float64) float64 {
	if a == b {
		if x < a {
			return 0
		}
		return 1
	}
	if a > b {
		// Reversed edges describe a shape that is solid near the centre and
		// fades out toward b (e.g. smoothstep(radius, 0, dist)).
		return 1 - smoothstep(b, a, x)
	}
	if x <= a {
		return 0
	}
	if x >= b {
		return 1
	}
	t := (x - a) / (b - a)
	return t * t * (3 - 2*t)
}

func cellMask(cell uint8, x, y float64) float64 {
	// x,y are in [-1,1] within the cell.
	r := math.Hypot(x, y)
	switch cell {
	case CellGlow:
		return math.Exp(-r * r * 5.5)
	case CellSpark:
		return math.Exp(-(x*x*24 + y*y*2.2))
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
	default:
		return 0
	}
}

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

func jitteredSpecks(x, y, scale, density float64, seed uint32) float64 {
	gx, gy := x*scale, y*scale
	ix, iy := math.Floor(gx), math.Floor(gy)
	fx, fy := gx-ix, gy-iy
	h := hash2(int(ix), int(iy), seed)
	if h < density {
		return 0
	}
	// Jitter the speck within its cell so the spots are not grid-aligned.
	cx := 0.2 + 0.6*hash2(int(ix), int(iy), seed+11)
	cy := 0.2 + 0.6*hash2(int(ix), int(iy), seed+23)
	d := math.Hypot(fx-cx, fy-cy)
	rad := 0.10 + 0.09*hash2(int(ix), int(iy), seed+37)
	return smoothstep(rad*1.6, rad*0.4, d)
}

// laserBurnSample returns alpha and scorched RGB for laser burn cells.
// Each cell is a single continuous scorch/ablation mark built from a
// noise-warped footprint, directional streaks and a few specks. There is no
// separated dark core or concentric rim, and peak opacity stays below opaque
// black so the surface texture remains visible through the burn.
func laserBurnSample(cell uint8, x, y float64) (alpha, cr, cg, cb float64) {
	seed := uint32(cell)*97 + 13
	variant := int(cell-CellLaserFloorA) % 2
	metal := cell == CellLaserMetalA || cell == CellLaserMetalB
	n1 := valueNoise(x*4.5+3.1, y*4.5+1.7, seed)
	n2 := valueNoise(x*11.0-2.0, y*11.0+4.0, seed+7)
	n3 := valueNoise(x*25.0, y*25.0, seed+19)

	// Noise-warped coordinates plus slight stretch along +Y (the decal quad is
	// stretched further along the incoming shot direction).
	wx := x*1.10 + (n1-0.5)*0.34
	wy := y*(0.80+0.08*float64(variant)) + (n2-0.5)*0.34
	r := math.Hypot(wx, wy)
	ang := math.Atan2(wy, wx)

	// Irregular footprint: monotonic falloff from an uneven, torn boundary.
	radius := 0.50 + 0.20*(n1-0.5) + 0.10*float64(variant) + 0.09*math.Sin(ang*3.0+float64(variant)*1.7)
	if radius < 0.24 {
		radius = 0.24
	}
	body := smoothstep(radius, radius*0.18, r)

	// Directional soot/ejecta smear biased toward one side.
	streakDir := 1.25 + float64(variant)*1.35
	da := ang - streakDir
	for da > math.Pi {
		da -= 2 * math.Pi
	}
	for da < -math.Pi {
		da += 2 * math.Pi
	}
	smear := math.Exp(-math.Pow(da/0.38, 2)) * smoothstep(1.0, 0.12, r) * smoothstep(0.04, 0.28, r)
	smear *= 0.35 + 0.65*n2

	// Sparse ash/ejecta specks outside the main footprint.
	speck := 0.0
	if r > 0.24 && r < 0.92 {
		speck = jitteredSpecks(x, y, 14.0, 0.84, seed+3) * 0.65
	}

	if !metal {
		// Soft, grainy soot/char smear. No opaque center.
		alpha = body*(0.42+0.20*n2) + smear*0.24 + speck*0.42
		if alpha > 0.78 {
			alpha = 0.78
		}
		// Warm charcoal with subtle ash lightening at the impact zone; tone
		// varies smoothly without a core/rim boundary.
		ash := smoothstep(0.34, 0.02, r) * 0.035
		tone := 0.085 + 0.065*n2 + 0.03*n3 + ash
		if n3 > 0.80 && r < 0.55 {
			tone += 0.10 // small ash flecks
		}
		cr = tone + 0.050
		cg = tone + 0.028
		cb = tone + 0.012
		return
	}

	// Metal: irregular melted/scorched scrape with radial ablation streaks and
	// tiny pits, but no concentric heat rim. A one-sided warm heat tint gives
	// the impact a directional melt sheen.
	meltDir := 0.65 + float64(variant)*2.15
	da = ang - meltDir
	for da > math.Pi {
		da -= 2 * math.Pi
	}
	for da < -math.Pi {
		da += 2 * math.Pi
	}
	heatSide := math.Exp(-math.Pow(da/0.55, 2)) * smoothstep(radius*0.95, radius*0.15, r)
	streaks := 0.0
	for i := 0; i < 5; i++ {
		a := float64(i)*1.26 + 0.35 + float64(variant)*0.55
		d := math.Abs(ang - a)
		for d > math.Pi {
			d = math.Abs(d - 2*math.Pi)
		}
		s := math.Exp(-math.Pow(d/0.13, 2)) * smoothstep(0.95, 0.16, r) * smoothstep(0.05, 0.26, r)
		streaks += s * (0.35 + 0.65*hash2(i, int(seed%29), seed))
	}
	if streaks > 1 {
		streaks = 1
	}
	pit := 0.0
	if r > 0.22 && r < 0.9 {
		pit = jitteredSpecks(x, y, 19.0, 0.87, seed+5) * 0.55
	}
	alpha = body*(0.48+0.20*n2) + streaks*0.26 + pit*0.40
	if alpha > 0.82 {
		alpha = 0.82
	}
	tone := 0.075 + 0.060*n2 + 0.03*n3
	// One-sided heat tint (warm brown/grey) rather than a full ring.
	cr = tone + 0.050 + heatSide*0.12
	cg = tone + 0.032 + heatSide*0.07
	cb = tone + 0.022 + heatSide*0.04
	if n3 > 0.83 && r < 0.5 {
		cr, cg, cb = tone+0.24, tone+0.20, tone+0.16 // tiny slag glint
	}
	return
}

func f64Frac(v float64) float64 { return v - math.Floor(v) }

func clamp01f64(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// Atlas builds the procedural sprite atlas. Cells are white with
// varying alpha so particles can be tinted by vertex color.
func Atlas() []byte {
	pix := make([]byte, AtlasSize*AtlasSize*4)
	for cell := uint8(0); cell < AtlasCols*AtlasRows; cell++ {
		cx := int(cell%AtlasCols) * CellPixels
		cy := int(cell/AtlasCols) * CellPixels
		for py := 0; py < CellPixels; py++ {
			for px := 0; px < CellPixels; px++ {
				u := (float64(px)+0.5)/CellPixels*2 - 1
				v := (float64(py)+0.5)/CellPixels*2 - 1
				alpha := cellMask(cell, u, v)
				if alpha < 0 {
					alpha = 0
				}
				if alpha > 1 {
					alpha = 1
				}
				i := ((cy+py)*AtlasSize + cx + px) * 4
				r, g, b := 1.0, 1.0, 1.0
				if cell == CellLaserFloorA || cell == CellLaserFloorB || cell == CellLaserMetalA || cell == CellLaserMetalB {
					_, r, g, b = laserBurnSample(cell, u, v)
				}
				pix[i] = byte(math.Round(clamp01f64(r) * 255))
				pix[i+1] = byte(math.Round(clamp01f64(g) * 255))
				pix[i+2] = byte(math.Round(clamp01f64(b) * 255))
				pix[i+3] = byte(math.Round(alpha * 255))
			}
		}
	}
	return pix
}
