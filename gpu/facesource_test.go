package gpu

import (
	"bytes"
	"testing"

	"github.com/go-text/typesetting/font"
	ebitentext "github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestFaceSourceOf_UnsafeInternalType pins the ebiten seam: FaceSourceOf reads
// the parsed *font.Face out of GoTextFaceSource.UnsafeInternal. If ebiten
// changes what UnsafeInternal returns, this fails — and FaceSourceOf must be
// updated to the new type (or the new accessor) before anything else.
func TestFaceSourceOf_UnsafeInternalType(t *testing.T) {
	_, raw := canvas.BundledFont(canvas.FamilySans, false)
	if len(raw) == 0 {
		t.Skip("bundled font unavailable")
	}
	src, err := ebitentext.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse ebiten source: %v", err)
	}
	inner := src.UnsafeInternal()
	f, ok := inner.(*font.Face)
	if !ok {
		t.Fatalf("ebiten changed what UnsafeInternal returns: got %T, want *font.Face — FaceSourceOf must be updated", inner)
	}
	if f == nil || f.Font == nil {
		t.Fatal("ebiten UnsafeInternal returned a face with no shared font — FaceSourceOf must be updated")
	}
	shared, ok := FaceSourceOf(src, raw)
	if !ok || shared == nil {
		t.Fatal("FaceSourceOf reported false for a real ebiten source — FaceSourceOf must be updated")
	}
}

// TestFaceSourceOf_MatchesParseFaceSource shows a shared source measures the
// same as a freshly parsed one: Advances agree for several strings at three
// sizes and two weights, and Height, Ascent and CapHeight agree per face.
func TestFaceSourceOf_MatchesParseFaceSource(t *testing.T) {
	_, raw := canvas.BundledFont(canvas.FamilySans, false)
	if len(raw) == 0 {
		t.Skip("bundled font unavailable")
	}
	esrc, err := ebitentext.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse ebiten source: %v", err)
	}
	shared, ok := FaceSourceOf(esrc, raw)
	if !ok {
		t.Fatal("FaceSourceOf reported false for a real ebiten source")
	}
	parsed, err := canvas.ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse canvas source: %v", err)
	}
	sizes := []float64{12, 16, 24}
	weights := []int{400, 700}
	strs := []string{
		"Hello, world",
		"Hg",
		"drag to reorder",
		"The quick brown fox 0123456789",
		"fi fl ffi — ligatures off",
	}
	for _, size := range sizes {
		for _, weight := range weights {
			a := shared.Face(size, weight, false)
			b := parsed.Face(size, weight, false)
			if a.Height() != b.Height() || a.Ascent() != b.Ascent() || a.CapHeight() != b.CapHeight() {
				t.Errorf("size %.0f weight %d: shared (h=%d asc=%d cap=%d) != parsed (h=%d asc=%d cap=%d)",
					size, weight, a.Height(), a.Ascent(), a.CapHeight(), b.Height(), b.Ascent(), b.CapHeight())
			}
			for _, s := range strs {
				if av, bv := a.Advance(s), b.Advance(s); av != bv {
					t.Errorf("size %.0f weight %d Advance(%q): shared=%d parsed=%d", size, weight, s, av, bv)
				}
			}
		}
	}
}
