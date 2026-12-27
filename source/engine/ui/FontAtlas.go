package ui

import "strings"
import "unicode"

// FontAtlas builds a 512x256 RGBA atlas. The default 8px ASCII glyphs live in
// the top-left 128x48 region, 16px Standard Galactic Alphabet glyphs occupy the
// top-right 256x96 region, and the lower half is solid white for rectangles.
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

		cell := int(ch - 32)
		draw_face := func(rows map[rune]string, origin_x, origin_y, cell_size, max_w, max_h int) {

			lines, ok := rows[ch]
			if ok == false {
				if upper := unicode.ToUpper(ch); upper != ch {

					lines, ok = rows[upper]
					if ok == false {
						lines, ok = rows['?']
					}

				} else {
					lines, ok = rows['?']
				}
			}
			if ok == false {
				return
			}
			glyph_lines := strings.Split(lines, "/")
			ox := origin_x + (cell%GlyphCols)*cell_size
			oy := origin_y + (cell/GlyphCols)*cell_size
			for gy := 0; gy < max_h && gy < len(glyph_lines); gy++ {

				line := glyph_lines[gy]
				for gx := 0; gx < max_w && gx < len(line); gx++ {
					if line[gx] == '#' {

						i := ((oy+gy)*AtlasWidth + ox + gx) * 4
						pix[i+3] = 255

					}
				}

			}

		}
		draw_face(glyphRows, 0, 0, GlyphCell, 5, 7)
		draw_face(galacticGlyphRows, GalacticAtlasX, 0, GalacticGlyphCell, 14, 14)

	}
	return pix

}
