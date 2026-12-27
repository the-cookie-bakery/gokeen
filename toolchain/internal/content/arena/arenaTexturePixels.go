package arena

func arenaTexturePixels(size int, kind string) []byte {

	data := make([]byte, 0, size*size*4)
	cell := size / 4
	panel := size / 2
	grain := func(x, y int) int {
		return ((x*7+y*13+(x*y)%5)%7 - 3) * 2
	}
	clamp_byte := func(v int) byte {

		if v < 0 {
			return 0
		} else if v > 255 {
			return 255
		} else {
			return byte(v)
		}

	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {

			g := grain(x, y)
			v := 0
			switch kind {

			case "grid":
				v = 228
				if (x/cell+y/cell)%2 == 1 {
					v = 214
				}
				if x%cell == 0 || y%cell == 0 {
					v = 150
				} else if x%cell == 1 || y%cell == 1 {
					v = 250
				}

			case "hazard":
				if ((x+y)/8)%2 == 0 {
					v = 236
				} else {
					v = 176
				}
				if y%32 == 0 || y%32 == 1 {
					v = 120
				}

			case "panel":
				base := 222
				if (x/panel+y/panel)%2 == 1 {
					base = 212
				}
				v = base
				lx, ly := x%panel, y%panel
				if lx == 0 || ly == 0 {
					v = 135
				} else if lx == 1 || ly == 1 {
					v = 248
				} else if lx == panel-1 || ly == panel-1 {
					v = 188
				}
				if (lx == 5 || lx == panel-6) && (ly == 5 || ly == panel-6) {
					v = 118
				} else if (lx == 6 || lx == panel-5) && (ly == 5 || ly == panel-6) {
					v = 246
				}

			case "ribs":
				v = 218
				if y%16 == 0 {
					v = 125
				} else if y%16 == 1 {
					v = 248
				} else if y%16 == 15 {
					v = 184
				}
				if (x%32 == 6 || x%32 == 26) && y%16 == 5 {
					v = 140
				}
				if (x%32 == 7 || x%32 == 27) && y%16 == 5 {
					v = 250
				}

			default: // plain
				v = 222

			}
			v += g
			// Sparse vertical scratch variation, deterministic and seamless.
			if kind != "plain" && (x*3+y*5)%37 == 0 {
				v -= 14
			}
			b := clamp_byte(v)
			data = append(data, b, b, b, 255)

		}
	}
	return data

}
