package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// FuzzSplitter feeds random layout areas, ratios, and handle sizes to
// Splitter.Layout. Must not panic and must not give either child a negative
// dimension.
func FuzzSplitter(f *testing.F) {
	f.Add(400, 300, 0.5, 6, 0)
	f.Add(0, 0, 0.5, 6, 0)
	f.Add(1, 1, 0.05, 2, 0)
	f.Add(1, 1, 0.95, 13, 1)
	f.Add(1<<20, 1, 0.3, 8, 0)
	f.Add(10, 10, 0.5, 20, 0) // handle larger than area

	f.Fuzz(func(t *testing.T, areaW, areaH int, ratio float64, handleSize, orientIdx int) {
		if ratio < 0.0 || ratio > 1.0 {
			return
		}
		if handleSize < 1 || handleSize > 1000 {
			return
		}
		orientation := SplitterOrientation(orientIdx % 2)
		first := testutil.NewFakeLeaf("first", 50, 50)
		second := testutil.NewFakeLeaf("second", 50, 50)
		sp := NewSplitter("sp", orientation)
		sp.Ratio = ratio
		sp.HandleMult = float64(handleSize) / 4
		sp.SetChildren(first, second)
		sp.Layout(render.Rect{X: 0, Y: 0, W: areaW, H: areaH})

		for _, child := range []struct {
			name string
			w    *testutil.FakeLeaf
		}{
			{"first", first},
			{"second", second},
		} {
			b := child.w.Bounds()
			if b.W < 0 {
				t.Errorf("%s: W=%d (negative) with areaW=%d ratio=%v handleSize=%d orientation=%d",
					child.name, b.W, areaW, ratio, handleSize, orientation)
			}
			if b.H < 0 {
				t.Errorf("%s: H=%d (negative) with areaH=%d ratio=%v handleSize=%d orientation=%d",
					child.name, b.H, areaH, ratio, handleSize, orientation)
			}
		}
	})
}
