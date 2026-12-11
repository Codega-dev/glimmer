package canvas

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// inkBounds is the smallest rectangle holding every pixel with any coverage —
// the ink box two renderings of one run are compared by.
func inkBounds(img *image.RGBA) (image.Rectangle, bool) {
	b := img.Bounds()
	minX, minY, maxX, maxY := b.Max.X, b.Max.Y, b.Min.X-1, b.Min.Y-1
	any := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A == 0 {
				continue
			}
			any = true
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	if !any {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// TestTextPathMatchesDrawText is the halo contract's foundation: the path
// TextPath returns covers exactly the ink DrawText fills — same pen math,
// same kerning, same shear — so a stroke over the path hugs the glyphs. The
// ink boxes must agree within 1px (the path's float32 coordinates and the
// rasteriser's coverage each round by a fraction of a pixel).
func TestTextPathMatchesDrawText(t *testing.T) {
	face := CPUFace(FamilySans, 24, 400, false)
	const s = "Ag"
	dot := image.Point{X: 10, Y: 40}

	filled := NewCPUSurface(120, 80)
	filled.Fill(TextPath(face, s, dot), color.RGBA{A: 0xff})
	drawn := NewCPUSurface(120, 80)
	drawn.DrawText(s, face, dot, color.RGBA{A: 0xff})

	fb, okF := inkBounds(filled.Image())
	db, okD := inkBounds(drawn.Image())
	if !okF || !okD {
		t.Fatalf("no ink: filled=%v drawn=%v", okF, okD)
	}
	for _, e := range []struct {
		name              string
		filled, drawnEdge int
	}{
		{"left", fb.Min.X, db.Min.X},
		{"top", fb.Min.Y, db.Min.Y},
		{"right", fb.Max.X, db.Max.X},
		{"bottom", fb.Max.Y, db.Max.Y},
	} {
		if d := e.filled - e.drawnEdge; d > 1 || d < -1 {
			t.Errorf("ink box %s edge: fill=%d draw=%d, differ by %d px (want within 1)",
				e.name, e.filled, e.drawnEdge, d)
		}
	}
}

// TestHaloPDFHasOneTextOp is the vector backend's halo contract: a page that
// strokes a run's halo and then draws the run emits exactly one text-show
// operator (TJ) for that run and exactly one stroke (S) — stamping the text
// at offsets instead would multiply the text ops, and a backing box would
// add fills the marks show through.
func TestHaloPDFHasOneTextOp(t *testing.T) {
	doc := NewPDFDocument(200, 100, 96)
	s := doc.AddPage()
	face := cpuFaceFor(FamilySans, 16, 400, false)
	dot := image.Point{X: 20, Y: 60}
	s.Stroke(TextPath(face, "Halo", dot), 6, color.RGBA{255, 255, 255, 255})
	s.DrawText("Halo", face, dot, color.RGBA{A: 0xff})

	k := pdfPtPerInch / float64(96)
	ser := &pdfSerializer{doc: doc, k: k, pw: 200 * k, ph: 100 * k}
	page := ser.serializePage(s)
	content := string(page.content)
	if n := strings.Count(content, "TJ\n"); n != 1 {
		t.Errorf("text-show operators = %d, want 1", n)
	}
	if n := strings.Count(content, "\nS\n"); n != 1 {
		t.Errorf("stroke operators = %d, want 1", n)
	}
}