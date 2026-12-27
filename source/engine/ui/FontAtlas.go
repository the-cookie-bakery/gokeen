package ui

import "strings"
import "unicode"

// FontAtlas builds a 128x128 RGBA atlas. The upper half contains 8x8 cells for
// ASCII 32..126; the lower half is solid white for drawing rectangles through
// the same texture binding.
func FontAtlas() []byte {

	pix := make([]byte, AtlasWidth*AtlasHeight*4)
	for y := 0; y < AtlasHeight; y++ {
		for x := 0; x < AtlasWidth; x++ {

			i := (y*AtlasWidth + x) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 255, 255, 255, 0
			if y >= AtlasHeight/2 {
				pix[i+3] = 255
			}

		}
	}
	for ch := rune(32); ch < 127; ch++ {

		rows, ok := glyphRows[ch]
		if ok == false {
			if upper := unicode.ToUpper(ch); upper != ch {

				rows, ok = glyphRows[upper]
				if ok == false {
					rows, ok = glyphRows['?']
				}

			} else {
				rows, ok = glyphRows['?']
			}
		}
		if ok == false {
			continue
		}
		cell := int(ch - 32)
		ox := (cell % GlyphCols) * GlyphCell
		oy := (cell / GlyphCols) * GlyphCell
		lines := strings.Split(rows, "/")
		for gy := 0; gy < 7 && gy < len(lines); gy++ {

			line := lines[gy]
			for gx := 0; gx < 5 && gx < len(line); gx++ {
				if line[gx] == '#' {

					i := ((oy+gy)*AtlasWidth + ox + gx) * 4
					pix[i+3] = 255

				}
			}

		}

	}
	return pix

}
