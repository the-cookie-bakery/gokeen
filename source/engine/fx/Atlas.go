// Package fx contains a small CPU particle/decal/beam system and the
// procedural sprite atlas used for combat and environmental effects.

package fx

import "math"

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
				if cell == CellAlert {
					alpha, r, g, b = alertSample(u, v)
				} else if cell == CellLaserFloorA || cell == CellLaserFloorB || cell == CellLaserMetalA || cell == CellLaserMetalB {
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
	CellFlat
	CellAlert
	CellFlame
	CellIceShard
)
