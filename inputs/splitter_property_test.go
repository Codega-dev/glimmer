package inputs

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestSplitter_ChildrenAlwaysWithinBounds checks that both children of a
// Splitter always get non-negative dimensions and stay within the Splitter's
// own bounds, regardless of how small the layout area is.
//
// This catches the case where r.W < firstW + handle: the second child
// would be given a negative width, which is undefined behaviour and causes
// downstream layout corruption.
func TestSplitter_ChildrenAlwaysWithinBounds(t *testing.T) {
	for seed := 0; seed < 500; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))

		orientation := SplitterOrientation(r.Intn(2))
		ratio := 0.05 + r.Float64()*0.9 // [0.05, 0.95)
		handleSize := r.Intn(12) + 2    // [2, 13]
		w := r.Intn(300) + 1            // [1, 300]
		h := r.Intn(300) + 1

		sp := NewSplitter("sp", orientation)
		sp.Ratio = ratio
		sp.HandleMult = float64(handleSize) / 4

		first := testutil.NewFakeLeaf("first", 50, 50)
		second := testutil.NewFakeLeaf("second", 50, 50)
		sp.SetChildren(first, second)

		area := render.Rect{X: 10, Y: 10, W: w, H: h}
		sp.Layout(area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			for _, child := range []struct {
				name string
				w    core.Widget
			}{
				{"first", first},
				{"second", second},
			} {
				b := child.w.Bounds()
				if b.W < 0 {
					t.Errorf("%s: W=%d (negative) with area.W=%d ratio=%.2f handleSize=%d orientation=%d",
						child.name, b.W, w, ratio, handleSize, orientation)
				}
				if b.H < 0 {
					t.Errorf("%s: H=%d (negative) with area.H=%d ratio=%.2f handleSize=%d orientation=%d",
						child.name, b.H, h, ratio, handleSize, orientation)
				}
				if b.IsEmpty() {
					continue
				}
				if b.X < area.X || b.Y < area.Y || b.Right() > area.Right() || b.Bottom() > area.Bottom() {
					t.Errorf("%s: bounds %+v outside splitter area %+v", child.name, b, area)
				}
			}
		})
	}
}
