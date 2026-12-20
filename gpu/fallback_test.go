package gpu

import (
	"fmt"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestFallbackMeasuresAsOnTheCPU: a line the fallback font has a part in is as
// wide, and has its carets in the same places, on both backends.
func TestFallbackMeasuresAsOnTheCPU(t *testing.T) {
	lines := []string{
		"ΔE ≤ 2.0", "α-synuclein at 10 µm", "μορφή Ωμέγα", "λ\u0301έ κϕ", "a ⚠\ufe0f b ✔",
		"a\u200eb\u200b\ufeffΔ\u2009c", "→ ≤ ∑", "plain words", "Δ\nκ",
	}
	for _, fam := range []canvas.Family{canvas.FamilySans, canvas.FamilySerif, canvas.FamilyMono} {
		for _, size := range []float64{11, 14.5, 33} {
			for _, weight := range []int{400, 600, 700} {
				for _, italic := range []bool{false, true} {
					g, c := NewEbitenFace(fam, size, weight, italic), canvas.CPUFace(fam, size, weight, italic)
					at := fmt.Sprintf("%s %v/%d italic=%v", fam.TypefaceName(), size, weight, italic)
					if g.(*ebitenFace).layout("a κ b") == nil {
						t.Fatalf("%s: the fallback has no part in a Greek letter", at)
					}
					for _, s := range lines {
						if a, b := g.Advance(s), c.Advance(s); a != b {
							t.Errorf("%s %q: GPU %d wide, CPU %d", at, s, a, b)
						}
						if a, b := g.CaretOffsets(s), c.CaretOffsets(s); !slices.Equal(a, b) {
							t.Errorf("%s %q: GPU carets %v, CPU %v", at, s, a, b)
						}
					}
				}
			}
		}
	}
}

// TestFallbackLayout: the fallback runs use the cut of the face's weight, and a
// line the face covers has no layout of its own.
func TestFallbackLayout(t *testing.T) {
	f := NewEbitenFace(canvas.FamilySans, 14, 700, true).(*ebitenFace)
	if f.layout("plain “words” → λ") != nil {
		t.Error("a line the face covers is laid out in runs")
	}
	line := f.layout("a κ")
	if line == nil || len(line.runs) != 2 {
		t.Fatalf("layout = %+v, want two runs", line)
	}
	run, cut := line.runs[1], canvas.FallbackCutFor(700, true)
	if !run.fallback || !run.oblique || run.face.Source != cachedSource(cut.File, cut.Bytes()) {
		t.Errorf("the Greek run is %+v, want the sheared bold cut", run)
	}
	if want := float64(f.Advance("a ")); run.x < want-1 || run.x > want+1 {
		t.Errorf("the Greek run starts at %v, want about %v", run.x, want)
	}
}
