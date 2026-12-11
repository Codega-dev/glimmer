package canvas

import (
	"bytes"
	"testing"

	"github.com/go-text/typesetting/font"
	"github.com/ricochet2200/glimmer/render/fonts"
)

// faceGTSource unwraps a Face built from a FaceSource back to its shared
// parsed source, failing the test when the face came from anywhere else.
func faceGTSource(t *testing.T, f Face) *gtSource {
	t.Helper()
	g, ok := f.(*goTextFace)
	if !ok {
		t.Fatalf("face is %T, want *goTextFace", f)
	}
	if g.src == nil {
		t.Fatal("face holds a nil parsed source")
	}
	return g.src
}

// TestFaceSource_SharesOneParsedSource pins the plan-668 rule: faces built
// from one FaceSource at three sizes and two weights, plus an oblique and a
// slanted one, all shape through the same parsed source. Parsing the same
// bytes again gives a different source — sharing happens through the value,
// not behind the caller's back.
func TestFaceSource_SharesOneParsedSource(t *testing.T) {
	raw := fonts.Optional("Geist-Variable.ttf")
	if len(raw) == 0 {
		t.Skip("bundled Geist-Variable.ttf unavailable")
	}
	src, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	faces := []Face{
		src.Face(12, 400, false),
		src.Face(16, 400, false),
		src.Face(24, 400, false),
		src.Face(12, 700, false),
		src.Face(16, 700, false),
		src.Face(24, 700, false),
		src.ObliqueFace(16, 400),
		src.SlantedFace(16, 400, -10),
	}
	want := faceGTSource(t, faces[0])
	for i, f := range faces[1:] {
		if got := faceGTSource(t, f); got != want {
			t.Errorf("face %d holds a different parsed source: sharing broken", i+1)
		}
	}
	again, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source again: %v", err)
	}
	if again.src == want {
		t.Error("second ParseFaceSource of the same bytes reused the parsed source: parse must be per call")
	}
}

// TestFaceSourceFromFont_MatchesParseFaceSource shows a source built over an
// already-parsed font measures the same as a freshly parsed one: Advances
// agree for several strings at three sizes and two weights, and Height,
// Ascent and CapHeight agree per face. The pre-parsed face stands in for the
// ebiten side's parse (same library, same NewFace wrapper); only the sharing
// direction differs.
func TestFaceSourceFromFont_MatchesParseFaceSource(t *testing.T) {
	raw := fonts.Optional("Geist-Variable.ttf")
	if len(raw) == 0 {
		t.Skip("bundled Geist-Variable.ttf unavailable")
	}
	parsedElsewhere, err := font.ParseTTF(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("parse font: %v", err)
	}
	shared := FaceSourceFromFont(parsedElsewhere.Font, raw)
	parsed, err := ParseFaceSource(raw)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	if shared.src.face == parsed.src.face {
		t.Fatal("shared source reused the parsed source's face: it must build its own")
	}
	sizes := []float64{12, 16, 24}
	weights := []int{400, 700}
	strs := []string{
		"Hello, world",
		"Hg",
		"drag to reorder",
		"The quick brown fox 0123456789",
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
