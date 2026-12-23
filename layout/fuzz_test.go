package layout

import (
	"fmt"
	"math/rand"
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

// FuzzGridMeasureMatchesArrange feeds random grids — column counts, spacings,
// sparse cells, hidden cells and spans, in fixed and auto-fit mode — to the
// Epic-1132.2 contract: laying a grid out at exactly the size Measure reported
// places every visible cell at no less than the size it measured, and MinSize
// never exceeds Measure on either axis. Must not panic.
func FuzzGridMeasureMatchesArrange(f *testing.F) {
	f.Add(3, 8, 8, 6, 0)
	f.Add(1, 0, 0, 1, 0)
	f.Add(4, 16, 16, 9, 1)
	f.Add(2, 4, 4, 3, 1)
	f.Add(20, 1, 1, 12, 0)

	f.Fuzz(func(t *testing.T, cols, gapX, gapY, nCells, flags int) {
		if cols < 1 || cols > 20 {
			return
		}
		if gapX < 0 || gapX > 64 || gapY < 0 || gapY > 64 {
			return
		}
		if nCells < 1 || nCells > 40 {
			return
		}
		// flags: bit 0 selects auto-fit mode, the remaining bits are consumed
		// per cell below (0 = a gap, 1 = hidden, 2 = a span).
		auto := flags&1 != 0
		g := NewGridLayout(cols, gapX, gapY)
		if auto {
			g.MinColumn = 40 // a track minimum above any granted width
		}
		r := rand.New(rand.NewSource(int64(cols*7919 + gapX*104729 + gapY*1299709 + nCells*31 + flags)))
		var cells []*testutil.FakeLeaf
		for i := 0; i < nCells; i++ {
			bit := r.Intn(8)
			if bit == 0 {
				// A gap: no widget at all, but the slot keeps its gutter.
				continue
			}
			leaf := testutil.NewFakeLeaf(fmt.Sprintf("f%d", i), r.Intn(80)+10, r.Intn(40)+5)
			if bit&2 != 0 {
				leaf.SetVisible(false)
			}
			if bit&4 != 0 && auto {
				leaf.Base().Hints.Span = r.Intn(4)
			}
			cells = append(cells, leaf)
			g.Add(leaf)
		}
		in := []core.Widget{}
		for _, c := range cells {
			in = append(in, c)
		}
		sz := g.Measure(in, render.Constraints{MaxW: 4096})
		g.Arrange(in, render.Rect{W: sz.W, H: sz.H})
		for _, c := range cells {
			if !c.Base().IsVisible() {
				continue
			}
			want := c.Measure(render.Constraints{})
			b := c.Bounds()
			if b.W < 0 || b.H < 0 {
				t.Errorf("grid cell got negative bounds %+v (cols=%d gap=%d/%d n=%d flags=%d)", b, cols, gapX, gapY, nCells, flags)
			}
			if b.W < want.W || b.H < want.H {
				t.Errorf("grid cell laid out at %+v, smaller than its measured %+v (cols=%d gap=%d/%d n=%d flags=%d)", b, want, cols, gapX, gapY, nCells, flags)
			}
		}
		ms := g.MinSize(in)
		if ms.W > sz.W || ms.H > sz.H {
			t.Errorf("MinSize %+v exceeds Measure %+v (cols=%d gap=%d/%d n=%d flags=%d)", ms, sz, cols, gapX, gapY, nCells, flags)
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
