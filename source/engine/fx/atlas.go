// Package fx contains a small CPU particle/decal/beam system and the
// procedural sprite atlas used for combat and environmental effects.
package fx

import "math"

const (
	AtlasSize  = 256
	AtlasCols  = 4
	AtlasRows  = 4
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
)

// Vertex is a world-space FX vertex consumed by the additive/alpha FX
// pipelines. Layout matches three Vulkan vertex attributes (stride 36).
type Vertex struct {
	Pos   [3]float32
	UV    [2]float32
	Color [4]float32
}

func hash2(x, y int, seed uint32) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + seed*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)
}

func smoothstep(a, b, x float64) float64 {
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
	default:
		return 0
	}
}

// Atlas builds the procedural 256x256 RGBA sprite atlas. Cells are white with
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
				pix[i], pix[i+1], pix[i+2] = 255, 255, 255
				pix[i+3] = byte(math.Round(alpha * 255))
			}
		}
	}
	return pix
}
