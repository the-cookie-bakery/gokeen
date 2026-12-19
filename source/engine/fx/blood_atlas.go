package fx

import "math"

// BloodAtlasSize is the resolution of the RGBA blood decal atlas. Each cell
// stores coverage (R), fluid thickness (G), wetness (B), and a highlight mask
// (A). The renderer tints coverage by the per-vertex species colour.
const (
	BloodAtlasSize   = 512
	BloodAtlasCols   = 4
	BloodAtlasRows   = 4
	BloodCellPixels  = BloodAtlasSize / BloodAtlasCols
	BloodCellSplat1  = 0
	BloodCellSplat2  = 1
	BloodCellSplat3  = 2
	BloodCellSplat4  = 3
	BloodCellPool1   = 4
	BloodCellPool2   = 5
	BloodCellRun1    = 6
	BloodCellRun2    = 7
	BloodCellStreak1 = 8
	BloodCellStreak2 = 9
	BloodCellStreak3 = 10
	BloodCellStreak4 = 11
	BloodCellSpeck1  = 12
	BloodCellSpeck2  = 13
	BloodCellSpeck3  = 14
	BloodCellSpeck4  = 15
)

// bloodBlob describes one metaball used to generate a liquid mask. x/y are
// cell-local coordinates in [-1,1], rx/ry are radii, rot is in radians.
type bloodBlob struct {
	x, y, rx, ry, rot float64
}

func bloodBump(x, y float64, b bloodBlob) float64 {
	dx, dy := x-b.x, y-b.y
	c, s := math.Cos(b.rot), math.Sin(b.rot)
	u := (dx*c + dy*s) / b.rx
	v := (-dx*s + dy*c) / b.ry
	q := u*u + v*v
	if q > 9 {
		return 0
	}
	return math.Exp(-q * 1.35)
}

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

func bloodCellField(cell int, x, y float64) (coverage, thickness, wetness float64) {
	seed := uint32(cell*977 + 31)
	blobs := make([]bloodBlob, 0, 48)
	switch {
	case cell < 4:
		// Directional impact splash. Lobes and satellites spread along +X so
		// the splat points in the direction the droplet was travelling.
		variant := float64(cell)
		blobs = append(blobs, bloodBlob{0, 0, 0.26 + 0.03*variant, 0.22, 0})
		n := 9 + cell
		for i := 0; i < n; i++ {
			t := float64(i) / float64(n-1)
			ang := (t - 0.5) * 2.4
			dist := 0.24 + 0.34*t
			bias := 0.45 + 0.55*math.Cos(ang)
			blobs = append(blobs, bloodBlob{
				x: 0.05 + math.Cos(ang)*dist*bias, y: math.Sin(ang) * dist * 1.05,
				rx: 0.17 + 0.08*hash2(i, 1, seed), ry: 0.11 + 0.07*hash2(i, 2, seed),
				rot: ang * 0.65,
			})
		}
		for i := 0; i < 28; i++ {
			ang := (hash2(i, 3, seed) - 0.5) * 2.6
			dist := 0.5 + 0.44*hash2(i, 4, seed)
			rad := 0.012 + 0.032*hash2(i, 5, seed)*hash2(i, 6, seed)
			blobs = append(blobs, bloodBlob{
				x: 0.08 + math.Cos(ang)*dist*(0.55+0.4*math.Cos(ang)), y: math.Sin(ang) * dist,
				rx: rad * (1.0 + 2.6*math.Abs(math.Cos(ang))), ry: rad, rot: ang,
			})
		}
	case cell < 6:
		// Floor pools are broad, rounded, and have a few heavier tendrils.
		blobs = append(blobs, bloodBlob{0, 0, 0.46, 0.40, 0})
		n := 11
		for i := 0; i < n; i++ {
			ang := float64(i)*2.39996 + float64(cell)*1.7
			dist := 0.16 + 0.22*hash2(i, 8, seed)
			blobs = append(blobs, bloodBlob{
				x: math.Cos(ang) * dist, y: math.Sin(ang) * dist * 0.88,
				rx: 0.20 + 0.10*hash2(i, 9, seed), ry: 0.15 + 0.08*hash2(i, 10, seed),
				rot: ang,
			})
		}
		for i := 0; i < 20; i++ {
			ang := float64(i)*2.39996 + float64(cell)*0.6
			dist := 0.48 + 0.42*hash2(i, 11, seed)
			rad := 0.014 + 0.035*hash2(i, 12, seed)
			blobs = append(blobs, bloodBlob{
				x: math.Cos(ang) * dist, y: math.Sin(ang) * dist * 0.85,
				rx: rad, ry: rad, rot: ang,
			})
		}
	case cell < 8:
		// Wall runs: a hit blot near the top with gravity streaks below it.
		blobs = append(blobs, bloodBlob{0, -0.50, 0.30, 0.19, 0})
		for i := 0; i < 6; i++ {
			x := (hash2(i, 13, seed) - 0.5) * 0.62
			start := -0.44 + 0.12*hash2(i, 14, seed)
			length := 0.45 + 0.45*hash2(i, 15, seed)
			rad := 0.030 + 0.040*hash2(i, 16, seed)
			blobs = append(blobs, bloodBlob{
				x: x, y: start + length*0.5, rx: rad, ry: length * 0.55, rot: 0,
			})
			blobs = append(blobs, bloodBlob{x: x, y: start + length, rx: rad * 1.7, ry: rad * 1.7, rot: 0})
		}
		for i := 0; i < 12; i++ {
			ang := math.Pi*0.5 + (hash2(i, 17, seed)-0.5)*2.2
			dist := 0.36 + 0.22*hash2(i, 18, seed)
			blobs = append(blobs, bloodBlob{
				x: math.Cos(ang) * dist, y: -0.50 + math.Sin(ang)*dist*0.55,
				rx: 0.018 + 0.028*hash2(i, 19, seed), ry: 0.018 + 0.028*hash2(i, 20, seed),
			})
		}
	case cell < 12:
		// Thin directional streaks left by grazing droplets.
		blobs = append(blobs, bloodBlob{-0.10 + 0.12*float64(cell-8), 0, 0.46, 0.075, 0})
		blobs = append(blobs, bloodBlob{0.44, 0.02, 0.13, 0.16, 0})
		for i := 0; i < 12; i++ {
			ang := (hash2(i, 21, seed) - 0.5) * 1.0
			dist := 0.45 + 0.42*hash2(i, 22, seed)
			rad := 0.012 + 0.026*hash2(i, 23, seed)
			blobs = append(blobs, bloodBlob{x: 0.1 + dist, y: math.Sin(ang) * dist * 0.32, rx: rad * 1.8, ry: rad})
		}
	default:
		// Satellite spatter stamps for light hits, headshots, and mist fallout.
		blobs = append(blobs, bloodBlob{0, 0, 0.11, 0.095, 0})
		for i := 0; i < 14; i++ {
			ang := float64(i)*2.39996 + float64(cell)
			dist := 0.18 + 0.72*hash2(i, 24, seed)
			rad := 0.016 + 0.038*hash2(i, 25, seed)
			blobs = append(blobs, bloodBlob{
				x: math.Cos(ang) * dist * 1.1, y: math.Sin(ang) * dist,
				rx: rad * 1.25, ry: rad, rot: ang,
			})
		}
	}

	field := 0.0
	for _, b := range blobs {
		field += bloodBump(x, y, b)
	}
	// Warp the field slightly so edges look torn instead of geometrically
	// perfect. The same warp is shared by thickness and wetness.
	warp := (bloodNoise(x, y, 9, seed) - 0.5) * 0.38
	edge := field + warp*0.65
	coverage = smoothstep(0.28, 0.40, edge)
	if coverage <= 0 {
		return 0, 0, 0
	}
	// Thickness peaks at the centre of the fluid and thins toward the rim.
	thickness = smoothstep(0.38, 1.55, field)
	// Wetness is strong everywhere but varies with fluid depth and fine grain.
	grain := bloodNoise(x, y, 17, seed+7)
	wetness = coverage * (0.72 + 0.20*thickness + 0.08*grain)
	if wetness > 1 {
		wetness = 1
	}
	return coverage, thickness, wetness
}

// BloodAtlas generates the RGBA liquid decal atlas. It is deterministic and
// built once at renderer startup.
func BloodAtlas() []byte {
	pix := make([]byte, BloodAtlasSize*BloodAtlasSize*4)
	for cell := 0; cell < BloodAtlasCols*BloodAtlasRows; cell++ {
		cx := (cell % BloodAtlasCols) * BloodCellPixels
		cy := (cell / BloodAtlasCols) * BloodCellPixels
		for py := 0; py < BloodCellPixels; py++ {
			for px := 0; px < BloodCellPixels; px++ {
				u := (float64(px)+0.5)/BloodCellPixels*2 - 1
				v := (float64(py)+0.5)/BloodCellPixels*2 - 1
				cov, thick, wet := bloodCellField(cell, u, v)
				// A narrow highlight mask follows the thicker/wetter regions.
				hi := cov * wet * (0.55 + 0.45*thick)
				i := ((cy+py)*BloodAtlasSize + cx + px) * 4
				pix[i] = byte(math.Round(cov * 255))
				pix[i+1] = byte(math.Round(thick * 255))
				pix[i+2] = byte(math.Round(wet * 255))
				pix[i+3] = byte(math.Round(hi * 255))
			}
		}
	}
	return pix
}
