package layout

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// FuzzVerticalLayout feeds random area dimensions, spacing, and child counts
// to VerticalLayout.Arrange. Must not panic; must not produce negative child
// bounds.
func FuzzVerticalLayout(f *testing.F) {
	f.Add(400, 300, 4, 3)
	f.Add(0, 0, 0, 0)
	f.Add(1, 1, 0, 1)
	f.Add(-1, 100, 5, 3)
	f.Add(1<<20, 1, 0, 10)
	f.Add(10000, 10000, 8, 6)

	f.Fuzz(func(t *testing.T, areaW, areaH, spacing, nChildren int) {
		if nChildren < 0 || nChildren > 50 {
			return
		}
		if spacing < 0 || spacing > 10000 {
			return
		}
		children := makeChildren(nChildren)
		vl := NewVerticalLayout(spacing)
		vl.Arrange(children, render.Rect{W: areaW, H: areaH})
		assertNoNegativeBounds(t, children, areaW, areaH, spacing)
	})
}

// FuzzHorizontalLayout mirrors FuzzVerticalLayout for horizontal arrangement.
func FuzzHorizontalLayout(f *testing.F) {
	f.Add(400, 300, 4, 3)
	f.Add(0, 0, 0, 0)
	f.Add(1, 1, 0, 1)
	f.Add(-1, 100, 5, 3)
	f.Add(1<<20, 1, 0, 10)
	f.Add(10000, 10000, 8, 6)

	f.Fuzz(func(t *testing.T, areaW, areaH, spacing, nChildren int) {
		if nChildren < 0 || nChildren > 50 {
			return
		}
		if spacing < 0 || spacing > 10000 {
			return
		}
		children := makeChildren(nChildren)
		hl := NewHorizontalLayout(spacing)
		hl.Arrange(children, render.Rect{W: areaW, H: areaH})
		assertNoNegativeBounds(t, children, areaW, areaH, spacing)
	})
}

// FuzzGridLayout feeds random cols, gap, and child counts to GridLayout.Arrange.
func FuzzGridLayout(f *testing.F) {
	f.Add(400, 300, 3, 4, 6)
	f.Add(0, 0, 1, 0, 0)
	f.Add(100, 100, 2, 4, 1)
	f.Add(1<<20, 1, 4, 0, 20)

	f.Fuzz(func(t *testing.T, areaW, areaH, cols, gap, nChildren int) {
		if cols < 1 || cols > 20 {
			return
		}
		if gap < 0 || gap > 1000 {
			return
		}
		if nChildren < 0 || nChildren > 50 {
			return
		}
		gl := NewGridLayout(cols, gap, gap)
		cells := make([]*testutil.FakeLeaf, nChildren)
		for i := range cells {
			cells[i] = testutil.NewFakeLeaf(fmt.Sprintf("g%d", i), 30, 30)
			gl.Add(cells[i])
		}
		gl.Arrange(nil, render.Rect{W: areaW, H: areaH})
		for _, c := range cells {
			b := c.Bounds()
			if b.W < 0 || b.H < 0 {
				t.Errorf("grid cell got negative bounds %+v (areaW=%d areaH=%d cols=%d gap=%d nChildren=%d)",
					b, areaW, areaH, cols, gap, nChildren)
			}
		}
	})
}

func makeChildren(n int) []core.Widget {
	children := make([]core.Widget, n)
	for i := range children {
		children[i] = testutil.NewFakeLeaf(fmt.Sprintf("c%d", i), 30, 20)
	}
	return children
}

func assertNoNegativeBounds(t *testing.T, children []core.Widget, areaW, areaH, spacing int) {
	t.Helper()
	for _, c := range children {
		b := c.Bounds()
		if b.W < 0 || b.H < 0 {
			t.Errorf("child got negative bounds %+v (areaW=%d areaH=%d spacing=%d nChildren=%d)",
				b, areaW, areaH, spacing, len(children))
		}
	}
}

// FuzzStackLayout feeds random area dimensions, alignments, and child counts
// to StackLayout.Arrange. Must not panic; must not produce negative child
// bounds.
func FuzzStackLayout(f *testing.F) {
	f.Add(400, 300, 0, 1, 3)
	f.Add(0, 0, 0, 0, 0)
	f.Add(1, 1, 2, 3, 1)
	f.Add(-1, 100, 1, 2, 3)
	f.Add(1<<20, 1, 3, 0, 10)
	f.Add(10000, 10000, 2, 2, 6)

	f.Fuzz(func(t *testing.T, areaW, areaH, alignH, alignV, nChildren int) {
		if nChildren < 0 || nChildren > 50 {
			return
		}
		aligns := []core.StackAlign{
			core.StackAlignStretch,
			core.StackAlignStart,
			core.StackAlignCenter,
			core.StackAlignEnd,
		}
		children := makeChildren(nChildren)
		for i, ch := range children {
			ch.Base().SetStackAlignH(aligns[((alignH+i)%len(aligns)+len(aligns))%len(aligns)])
			ch.Base().SetStackAlignV(aligns[((alignV+i)%len(aligns)+len(aligns))%len(aligns)])
		}
		sl := NewStackLayout()
		sl.Arrange(children, render.Rect{W: areaW, H: areaH})
		assertNoNegativeBounds(t, children, areaW, areaH, 0)
	})
}
