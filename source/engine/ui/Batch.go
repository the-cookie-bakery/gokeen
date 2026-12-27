package ui

import "unicode"

// Batch accumulates UI triangles for one frame.
type Batch struct {
	Width, Height float32
	Vertices      []Vertex
}

func (b *Batch) Reset(width, height float32) {

	b.Width, b.Height = width, height
	b.Vertices = b.Vertices[:0]

}

func (b *Batch) Rect(x, y, w, h float32, c Color) {

	if w <= 0 || h <= 0 {
		return
	}
	const u, v = 0.5, 0.75 // inside the solid white lower half of the atlas
	col := [4]float32{c.R, c.G, c.B, c.A}
	b.Vertices = append(b.Vertices,
		Vertex{[2]float32{x, y}, [2]float32{u, v}, col},
		Vertex{[2]float32{x + w, y}, [2]float32{u, v}, col},
		Vertex{[2]float32{x + w, y + h}, [2]float32{u, v}, col},
		Vertex{[2]float32{x, y}, [2]float32{u, v}, col},
		Vertex{[2]float32{x + w, y + h}, [2]float32{u, v}, col},
		Vertex{[2]float32{x, y + h}, [2]float32{u, v}, col},
	)

}

func (b *Batch) Outline(x, y, w, h, thickness float32, c Color) {

	b.Rect(x, y, w, thickness, c)
	b.Rect(x, y+h-thickness, w, thickness, c)
	b.Rect(x, y, thickness, h, c)
	b.Rect(x+w-thickness, y, thickness, h, c)

}

// Tri draws a solid-colour triangle from three screen-space points.
func (b *Batch) Tri(p0, p1, p2 [2]float32, c Color) {

	const u, v = 0.5, 0.75 // inside the solid white lower half of the atlas
	col := [4]float32{c.R, c.G, c.B, c.A}
	b.Vertices = append(b.Vertices,
		Vertex{p0, [2]float32{u, v}, col},
		Vertex{p1, [2]float32{u, v}, col},
		Vertex{p2, [2]float32{u, v}, col},
	)

}

// Quad draws a solid-colour quad from four screen-space points in winding
// order. It is used by editor overlays for projected cube faces.
func (b *Batch) Quad(p0, p1, p2, p3 [2]float32, c Color) {

	const u, v = 0.5, 0.75
	col := [4]float32{c.R, c.G, c.B, c.A}
	b.Vertices = append(b.Vertices,
		Vertex{p0, [2]float32{u, v}, col},
		Vertex{p1, [2]float32{u, v}, col},
		Vertex{p2, [2]float32{u, v}, col},
		Vertex{p0, [2]float32{u, v}, col},
		Vertex{p2, [2]float32{u, v}, col},
		Vertex{p3, [2]float32{u, v}, col},
	)

}

func (b *Batch) Line(x0, y0, x1, y1, thickness float32, c Color) {

	dx, dy := x1-x0, y1-y0
	length := float32Sqrt(dx*dx + dy*dy)
	if length < 1e-4 {
		return
	}
	nx, ny := -dy/length*thickness*0.5, dx/length*thickness*0.5
	const u, v = 0.5, 0.75
	col := [4]float32{c.R, c.G, c.B, c.A}
	b.Vertices = append(b.Vertices,
		Vertex{[2]float32{x0 + nx, y0 + ny}, [2]float32{u, v}, col},
		Vertex{[2]float32{x1 + nx, y1 + ny}, [2]float32{u, v}, col},
		Vertex{[2]float32{x1 - nx, y1 - ny}, [2]float32{u, v}, col},
		Vertex{[2]float32{x0 + nx, y0 + ny}, [2]float32{u, v}, col},
		Vertex{[2]float32{x1 - nx, y1 - ny}, [2]float32{u, v}, col},
		Vertex{[2]float32{x0 - nx, y0 - ny}, [2]float32{u, v}, col},
	)

}

// Text draws text with its top-left at (x, y). Lowercase letters share the
// uppercase glyphs. Each glyph's advance is 6*scale pixels; the glyph quad is
// 8*scale pixels wide so the padded atlas cell is sampled without bleeding.
func (b *Batch) Text(x, y, scale float32, text string, c Color) float32 {

	cursor := x
	col := [4]float32{c.R, c.G, c.B, c.A}
	start_x := x
	for _, raw := range text {

		if raw == '\n' {

			x = start_x
			y += 9 * scale
			cursor = x
			continue

		}
		r := raw
		if r < 32 || r > 126 {
			r = '?'
		}
		if _, ok := glyphRows[r]; ok == false {
			if upper := unicode.ToUpper(r); upper >= 32 && upper <= 126 {
				if _, ok2 := glyphRows[upper]; ok2 == true {
					r = upper
				} else {
					r = '?'
				}
			} else {
				r = '?'
			}
		}
		cell := int(r - 32)
		// Inset the sampled UV rectangle by half a texel so linear filtering
		// never bleeds pixels from the neighbouring atlas cell.
		u0 := (float32(cell%GlyphCols)*GlyphCell + 0.5) / AtlasWidth
		v0 := (float32(cell/GlyphCols)*GlyphCell + 0.5) / AtlasHeight
		u1 := u0 + (GlyphCell-1)/float32(AtlasWidth)
		v1 := v0 + (GlyphCell-1)/float32(AtlasHeight)
		x0, y0 := cursor, y
		x1, y1 := cursor+GlyphCell*scale, y+GlyphCell*scale
		if r != ' ' {
			b.Vertices = append(b.Vertices,
				Vertex{[2]float32{x0, y0}, [2]float32{u0, v0}, col},
				Vertex{[2]float32{x1, y0}, [2]float32{u1, v0}, col},
				Vertex{[2]float32{x1, y1}, [2]float32{u1, v1}, col},
				Vertex{[2]float32{x0, y0}, [2]float32{u0, v0}, col},
				Vertex{[2]float32{x1, y1}, [2]float32{u1, v1}, col},
				Vertex{[2]float32{x0, y1}, [2]float32{u0, v1}, col},
			)
		}
		cursor += 6 * scale

	}
	return cursor - x

}

func (b *Batch) TextCentered(cx, y, scale float32, text string, c Color) {

	w := TextWidth(text, scale)
	b.Text(cx-w*0.5, y, scale, text, c)

}

func (b *Batch) TextRight(x_right, y, scale float32, text string, c Color) {

	w := TextWidth(text, scale)
	b.Text(x_right-w, y, scale, text, c)

}

var (
	ColorWhite = RGB(1, 1, 1)
	ColorInk   = RGB(0.03, 0.04, 0.06)
	ColorPanel = RGBA(0.04, 0.055, 0.085, 0.92)
	ColorLine  = RGB(0.28, 0.62, 0.66)
	ColorDim   = RGB(0.55, 0.60, 0.66)
	ColorGold  = RGB(0.95, 0.72, 0.25)
	ColorRed   = RGB(0.85, 0.24, 0.22)
	ColorGreen = RGB(0.35, 0.80, 0.42)
)
