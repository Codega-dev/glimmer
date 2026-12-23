package gpu

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// mixedRunText is a long run of Greek letters, the kind of string SplitFallback
// hands to the fallback font and the cache exists to lay out once.
const mixedRunText = "μορφή Ωμέγα α λ κ σ τ υ φ χ ψ ω ΔΕ "

// BenchmarkMixedLineLayout lays out a line with Greek letters in a
// proportional and a fixed-width face, the two paths (*ebitenFace).layout
// takes: glyph origins for a proportional face, one cell per cluster for a
// fixed-width one. It measures the repeated Advance of the same line — the
// draw and caret loop this package serves.
func BenchmarkMixedLineLayout(b *testing.B) {
	for _, fam := range []canvas.Family{canvas.FamilySans, canvas.FamilyMono} {
		f := NewEbitenFace(fam, 14, 400, false).(*ebitenFace)
		b.Run(fam.TypefaceName(), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				f.Advance(mixedRunText)
			}
		})
	}
}
