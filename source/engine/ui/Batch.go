package ui

import "math"
import "strings"
import "unicode"

// Batch accumulates UI triangles for one frame.
type Batch struct {
	Width, Height float32
	// PixelScale converts logical menu coordinates to framebuffer pixels.
	PixelScale float32
	Vertices   []Vertex
	// Font selects the atlas face used by Text and its centered/right helpers.
	Font FontFace
}

// SetFont selects the atlas face used for subsequent Text calls.
func (b *Batch) SetFont(face FontFace) {
	b.Font = face
}

func (b *Batch) Reset(width, height float32) {

	b.Width, b.Height = width, height
	b.PixelScale = 0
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
	return b.textFace(x, y, scale, text, c, b.Font)
}

// TextFace draws text using an explicit font face without changing Batch.Font.
func (b *Batch) TextFace(x, y, scale float32, text string, c Color, face FontFace) float32 {
	return b.textFace(x, y, scale, text, c, face)
}

// TypeScale aligns bitmap strokes with whole physical pixels on scaled canvases.
func (b *Batch) TypeScale(scale float32) float32 {

	if b.PixelScale > 0 {
		return max(1, float32(math.Floor(float64(scale*b.PixelScale+.26)))) / b.PixelScale
	} else {
		return scale
	}

}

// FitLine bounds a single row. Editable fields keep the caret in view.
func (b *Batch) FitLine(text string, scale, width float32, should_keep_tail bool) string {

	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) == true {
			return ' '
		} else {
			return r
		}
	}, text)
	scale = b.TypeScale(scale)
	if scale <= 0 || width <= 0 {
		return ""
	} else if TextWidthFace(text, scale, b.Font) <= width {
		return text
	} else {

		advance := float32(6)
		if b.Font == FontGalactic {
			advance = 15
		}
		count := max(0, int((width/scale+1)/advance))
		runes := []rune(text)
		if should_keep_tail == true {
			return string(runes[len(runes)-count:])
		} else if count < 4 {
			return string(runes[:count])
		} else {
			return string(runes[:count-3]) + "..."
		}

	}

}

func (b *Batch) textFace(x, y, scale float32, text string, c Color, face FontFace) float32 {

	scale = b.TypeScale(scale)
	pixel := b.PixelScale
	if pixel <= 0 {
		pixel = 1
	}
	x = float32(math.Round(float64(x*pixel))) / pixel
	y = float32(math.Round(float64(y*pixel))) / pixel
	cursor := x
	col := [4]float32{c.R, c.G, c.B, c.A}
	start_x := x
	galactic := face == FontGalactic
	cell_size := float32(GlyphCell)
	advance := float32(6)
	line_height := float32(9)
	atlas_x := float32(0)
	if galactic == true {

		cell_size = GalacticGlyphCell
		advance = 15
		line_height = 18
		atlas_x = GalacticAtlasX

	}
	for _, raw := range text {

		if raw == '\n' {

			x = start_x
			y += line_height * scale
			cursor = x
			continue

		}
		r := raw
		if r < 32 || r > 126 {
			r = '?'
		}
		rows := glyphRows
		if galactic == true {
			rows = galacticGlyphRows
		}
		if _, ok := rows[r]; ok == false {
			if upper := unicode.ToUpper(r); upper >= 32 && upper <= 126 {
				if _, ok2 := rows[upper]; ok2 == true {
					r = upper
				} else {
					r = '?'
				}
			} else {
				r = '?'
			}
		}
		cell := int(r - 32)
		// Rasterization samples at pixel centres. Map edges to texel edges
		// so the first stem is as wide as the remaining stems.
		u0 := (atlas_x + float32(cell%GlyphCols)*cell_size) / AtlasWidth
		v0 := float32(cell/GlyphCols) * cell_size / AtlasHeight
		u1 := u0 + cell_size/AtlasWidth
		v1 := v0 + cell_size/AtlasHeight
		x0, y0 := cursor, y
		x1, y1 := cursor+cell_size*scale, y+cell_size*scale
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
		cursor += advance * scale

	}
	return cursor - x

}

func (b *Batch) TextCentered(cx, y, scale float32, text string, c Color) {

	w := TextWidthFace(text, b.TypeScale(scale), b.Font)
	b.Text(cx-w*0.5, y, scale, text, c)

}

func (b *Batch) TextRight(x_right, y, scale float32, text string, c Color) {

	w := TextWidthFace(text, b.TypeScale(scale), b.Font)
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
