package ui

import "testing"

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
