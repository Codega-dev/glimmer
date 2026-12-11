package canvas

import (
	"strconv"
	"sync"
	"testing"
)

// TestShapeFromTwoGoroutines: every face shapes through the one package-level
// HarfbuzzShaper, whose scratch buffers are shared state. Two faces on
// different sources (so gtSource.mu does not serialise them) shape at once,
// the way the headless harness's parallel tests do; run under -race this
// fails if any shaper use escapes shaperMu.
func TestShapeFromTwoGoroutines(t *testing.T) {
	faces := []*goTextFace{
		newGoTextFace(bundledSource(FamilySans, false), 14, 400, false),
		newGoTextFace(bundledSource(FamilyMono, false), 14, 400, false),
	}
	var wg sync.WaitGroup
	for _, f := range faces {
		wg.Add(1)
		go func(f *goTextFace) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				n := 0
				f.shapeGlyphs("shaped from two goroutines "+strconv.Itoa(i), false, func(glyphInstance) { n++ })
				if n == 0 {
					t.Error("shaping produced no glyphs")
					return
				}
			}
		}(f)
	}
	wg.Wait()
}
