package ui

import "testing"

func TestBoundedBitmapText(t *testing.T) {

	b := Batch{PixelScale: .64}
	for _, face := range []FontFace{FontDefault, FontGalactic} {

		b.SetFont(face)
		if TextWidthFace("AA\nBBBB\nC", 2, face) != TextWidthFace("BBBB", 2, face) {
			t.Fatal("multiline extent must use the longest line")
		}
		width := TextWidthFace("ABCDE", b.TypeScale(2), face)
		if got := b.FitLine("ABCDEFGHI", 2, width, false); got != "AB..." {
			t.Fatalf("overflow label: %q", got)
		}
		if got := b.FitLine("ABøDEFGH_", 2, width, true); got != "EFGH_" {
			t.Fatalf("lost active field suffix: %q", got)
		}
		if got := b.FitLine("A\nB", 2, width, false); got != "A B" {
			t.Fatalf("untrusted row break: %q", got)
		}

	}

}

func TestFontAtlasAndBatch(t *testing.T) {

	atlas := FontAtlas()
	if len(atlas) != AtlasWidth*AtlasHeight*4 {
		t.Fatalf("atlas size %d", len(atlas))
	}
	// 'A' cell must contain opaque pixels.
	cell := int('A' - 32)
	ox, oy := (cell%GlyphCols)*GlyphCell, (cell/GlyphCols)*GlyphCell
	opaque := 0
	for y := 0; y < GlyphCell; y++ {
		for x := 0; x < GlyphCell; x++ {

			i := ((oy+y)*AtlasWidth + ox + x) * 4
			if atlas[i+3] == 255 {
				opaque++
			}

		}
	}
	if opaque == 0 {
		t.Fatal("A glyph has no opaque pixels")
	}
	// Lower half must be solid white for rectangle drawing.
	i := ((AtlasHeight/2)*AtlasWidth)*4 + 3
	if atlas[i] != 255 {
		t.Fatal("white region is not opaque")
	}
	// The Standard Galactic Alphabet face occupies the right-hand 16px grid.
	galactic_opaque := 0
	gx0 := GalacticAtlasX + (cell%GlyphCols)*GalacticGlyphCell
	gy0 := (cell / GlyphCols) * GalacticGlyphCell
	for y := 0; y < GalacticGlyphCell; y++ {
		for x := 0; x < GalacticGlyphCell; x++ {

			gi := ((gy0+y)*AtlasWidth + gx0 + x) * 4
			if atlas[gi+3] == 255 {
				galactic_opaque++
			}

		}
	}
	if galactic_opaque == 0 {
		t.Fatal("galactic A glyph has no opaque pixels")
	}

	b := &Batch{}
	b.Reset(1280, 720)
	b.Rect(10, 20, 30, 40, ColorWhite)
	if len(b.Vertices) != 6 {
		t.Fatalf("rect vertices: %d", len(b.Vertices))
	}
	if b.Vertices[0].Pos != [2]float32{10, 20} || b.Vertices[2].Pos != [2]float32{40, 60} {
		t.Fatalf("rect corners: %+v", b.Vertices)
	}
	b.Reset(1280, 720)
	b.Quad([2]float32{0, 0}, [2]float32{10, 0}, [2]float32{10, 10}, [2]float32{0, 10}, ColorWhite)
	if len(b.Vertices) != 6 {
		t.Fatalf("quad vertices: %d", len(b.Vertices))
	}
	if b.Vertices[0].UV != [2]float32{0.5, 0.75} {
		t.Fatalf("quad UV: %+v", b.Vertices[0].UV)
	}
	b.Reset(1280, 720)
	b.Tri([2]float32{0, 0}, [2]float32{10, 0}, [2]float32{5, 10}, ColorWhite)
	if len(b.Vertices) != 3 {
		t.Fatalf("tri vertices: %d", len(b.Vertices))
	}
	b.Reset(1280, 720)
	w := b.Text(100, 50, 2, "GOKEEN", ColorWhite)
	if w != 6*6*2 {
		t.Fatalf("text advance = %v", w)
	}
	if TextWidth("GOKEEN", 2) != 6*6*2-2 {
		t.Fatalf("text width = %v", TextWidth("GOKEEN", 2))
	}
	if len(b.Vertices) == 0 {
		t.Fatal("text produced no vertices")
	}
	for _, v := range b.Vertices {

		if v.Pos[0] < 100 || v.Pos[0] > 100+w+4 {
			t.Fatalf("glyph outside expected span: %+v", v.Pos)
		}
		if v.UV[0] < 0 || v.UV[0] > 1 || v.UV[1] < 0 || v.UV[1] > 1 {
			t.Fatalf("UV out of range: %+v", v.UV)
		}

	}

}

func TestGalacticFontFaceSelection(t *testing.T) {

	b := &Batch{}
	b.SetFont(FontGalactic)
	b.Text(0, 0, 2, "A", ColorWhite)
	if len(b.Vertices) == 0 {
		t.Fatal("galactic text produced no vertices")
	}
	// 'A' is cell 33 in row 2 of the galactic face (rows 8..13).
	min_v, max_v := float32(1), float32(0)
	for _, v := range b.Vertices {

		if v.UV[1] < min_v {
			min_v = v.UV[1]
		}
		if v.UV[1] > max_v {
			max_v = v.UV[1]
		}

	}
	if min_v >= 0.5 || max_v > 0.5 || min_v == max_v {
		t.Fatalf("galactic UV range = %v..%v, want in top half", min_v, max_v)
	}
	b2 := &Batch{}
	b2.TextFace(0, 0, 1, "A", ColorWhite, FontGalactic)
	if len(b2.Vertices) == 0 || b2.Font != FontDefault {
		t.Fatal("TextFace changed batch font or drew nothing")
	}

}
