package fx

import "math"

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
