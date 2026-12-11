package layout_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// wrapLeaf is a leaf whose height depends on the width it is measured at: a
// 1000px line of text wrapped at MaxW, 20px per line.
type wrapLeaf struct{ *core.BaseWidget }

func newWrapLeaf(id string) *wrapLeaf { return &wrapLeaf{core.NewBaseWidget(id)} }

func (w *wrapLeaf) Measure(c render.Constraints) render.Size {
	mw := c.MaxW
	if mw <= 0 {
		return render.Size{W: 1000, H: 20}
	}
	return render.Size{W: mw, H: 20 * ((1000 + mw - 1) / mw)}
}
func (w *wrapLeaf) Layout(r render.Rect) { w.SetBounds(r) }

// autoRoot hosts g in a plain widget with the items as children.
func autoRoot(g *layout.GridLayout, items ...core.Widget) *core.BaseWidget {
	root := core.NewBaseWidget("root")
	root.SetLayout(g)
	for _, it := range items {
		root.AddChild(it)
	}
	return root
}

func leaves(n, h int) []core.Widget {
	out := make([]core.Widget, n)
	for i := range out {
		out[i] = testutil.NewFakeLeaf("l", 50, h)
	}
	return out
}

func TestAutoGridColumnCount(t *testing.T) {
	cases := []struct{ w, min, gap, want int }{
		{1152, 220, 16, 4}, {712, 220, 16, 3}, {372, 220, 16, 1}, {100, 220, 16, 1},
		{4*220 + 3*16, 220, 16, 4}, {4*220 + 3*16 - 1, 220, 16, 3}, {0, 220, 16, 1},
	}
	for _, tc := range cases {
		g := layout.NewAutoGridLayout(tc.min, tc.gap, tc.gap)
		items := leaves(6, 10)
		g.Arrange(items, render.Rect{W: tc.w, H: 500})
		if got := g.Columns(); got != tc.want {
			t.Errorf("width %d: Columns() = %d, want %d", tc.w, got, tc.want)
		}
	}
}

func TestAutoGridTracksFillWidth(t *testing.T) {
	g := layout.NewAutoGridLayout(220, 16, 16)
	items := leaves(3, 10)
	g.Arrange(items, render.Rect{W: 712, H: 100})
	want := []int{227, 227, 226}
	x := 0
	for i, it := range items {
		b := it.Bounds()
		if b.W != want[i] || b.X != x {
			t.Errorf("item %d: x=%d w=%d, want x=%d w=%d", i, b.X, b.W, x, want[i])
		}
		x += b.W + 16
	}
	if r := items[2].Bounds().Right(); r != 712 {
		t.Errorf("last item ends at %d, want 712", r)
	}
}

func TestAutoGridSpanFullAndClamp(t *testing.T) {
	arrange := func(w int, items ...core.Widget) {
		g := layout.NewAutoGridLayout(220, 16, 16)
		g.Arrange(items, render.Rect{W: w, H: 500})
	}
	a, full := testutil.NewFakeLeaf("a", 50, 10), testutil.NewFakeLeaf("f", 50, 10)
	full.SetGridSpan(core.SpanFull)
	arrange(1152, a, full)
	if full.Bounds().X != 0 || full.Bounds().W != 1152 || full.Bounds().Y <= a.Bounds().Y {
		t.Errorf("full item = %v, a = %v", full.Bounds(), a.Bounds())
	}

	for _, tc := range []struct{ w, wantW int }{{372, 372}, {712, 712}, {1152, 3*276 + 2*16}} {
		s := testutil.NewFakeLeaf("s", 50, 10)
		s.SetGridSpan(3)
		arrange(tc.w, s)
		if s.Bounds().W != tc.wantW {
			t.Errorf("span 3 at %d: w=%d, want %d", tc.w, s.Bounds().W, tc.wantW)
		}
	}

	// span 0 behaves as 1
	z1, z2 := testutil.NewFakeLeaf("z1", 50, 10), testutil.NewFakeLeaf("z2", 50, 10)
	arrange(1152, z1, z2)
	if z1.Bounds().Y != z2.Bounds().Y || z2.Bounds().X != 276+16 {
		t.Errorf("span 0: %v %v", z1.Bounds(), z2.Bounds())
	}

	// an item that does not fit the rest of the row wraps (4 columns)
	p, q, r := testutil.NewFakeLeaf("p", 50, 10), testutil.NewFakeLeaf("q", 50, 10), testutil.NewFakeLeaf("r", 50, 10)
	p.SetGridSpan(3)
	q.SetGridSpan(2)
	arrange(1152, p, q, r)
	if q.Bounds().Y <= p.Bounds().Y || q.Bounds().X != 0 {
		t.Errorf("q should wrap: p=%v q=%v", p.Bounds(), q.Bounds())
	}
	if r.Bounds().Y != q.Bounds().Y {
		t.Errorf("r should share q's row: q=%v r=%v", q.Bounds(), r.Bounds())
	}
}

func TestAutoGridRowsTakeTallest(t *testing.T) {
	g := layout.NewAutoGridLayout(100, 10, 10)
	a, b, c := testutil.NewFakeLeaf("a", 50, 40), testutil.NewFakeLeaf("b", 50, 90), testutil.NewFakeLeaf("c", 50, 20)
	c.SetGridSpan(core.SpanFull)
	g.Arrange([]core.Widget{a, b, c}, render.Rect{W: 210, H: 500})
	if a.Bounds().H != 90 || b.Bounds().H != 90 {
		t.Errorf("row heights a=%d b=%d, want 90", a.Bounds().H, b.Bounds().H)
	}
	if c.Bounds().Y != 100 {
		t.Errorf("next row y = %d, want 100", c.Bounds().Y)
	}
}

func TestAutoGridMeasureMatchesArrange(t *testing.T) {
	for _, w := range []int{1152, 712, 372} {
		g := layout.NewAutoGridLayout(220, 16, 16)
		g.InnerPadding = render.Box{Left: 8, Top: 8, Right: 8, Bottom: 8}
		items := []core.Widget{newWrapLeaf("a"), newWrapLeaf("b"), newWrapLeaf("c"), testutil.NewFakeLeaf("d", 50, 30)}
		items[3].Base().SetGridSpan(core.SpanFull)
		sz := g.Measure(items, render.Constraints{MaxW: w})
		if sz.W != w {
			t.Errorf("width %d: Measure W = %d", w, sz.W)
		}
		g.Arrange(items, render.Rect{W: w, H: sz.H})
		if bottom := items[3].Bounds().Bottom() + 8; bottom != sz.H {
			t.Errorf("width %d: Measure H = %d, Arrange bottom = %d", w, sz.H, bottom)
		}
	}
	g := layout.NewAutoGridLayout(220, 16, 16)
	items := leaves(3, 10)
	sz := g.Measure(items, render.Constraints{})
	if g.Columns() != 1 || sz.H != 3*10+2*16 || sz.W != 220 {
		t.Errorf("unbounded: cols=%d size=%v", g.Columns(), sz)
	}
}

func TestAutoGridMinSize(t *testing.T) {
	g := layout.NewAutoGridLayout(220, 16, 16)
	g.InnerPadding = render.Box{Left: 4, Top: 4, Right: 4, Bottom: 4}
	items := leaves(4, 10)
	for _, it := range items {
		it.Base().SetMinSize(30, 12)
	}
	items[0].Base().SetMinSize(300, 12)
	ms := g.MinSize(items)
	if ms.W != 308 || ms.H != 4*12+3*16+8 {
		t.Errorf("one-column MinSize = %v", ms)
	}
	sz := g.Measure(items, render.Constraints{MaxW: 1152})
	ms = g.MinSize(items)
	if ms.H != 12+8 {
		t.Errorf("MinSize H after 4-col pass = %d, want 20", ms.H)
	}
	if ms.H > sz.H || ms.W > sz.W {
		t.Errorf("MinSize %v exceeds Measure %v", ms, sz)
	}
}

func TestAutoGridHugThenScroll(t *testing.T) {
	g := layout.NewAutoGridLayout(100, 10, 10)
	items := leaves(3, 50) // one column at width 100: rows 50, 50, 50
	g.Arrange(items, render.Rect{W: 100, H: 100})
	if items[2].Bounds().Bottom() != 170 || items[0].Bounds().H != 50 {
		t.Errorf("non-stretch rows should keep height: %v", items[2].Bounds())
	}
	items = leaves(3, 50)
	items[1].Base().SetStretch(0, 1)
	items[1].Base().SetMinSize(0, 20)
	g.Arrange(items, render.Rect{W: 100, H: 100})
	// natural 170, area 100: the stretch row gives up 70 but floors at 20 -> 30 give-up
	if h := items[1].Bounds().H; h != 20 {
		t.Errorf("stretch row height = %d, want 20", h)
	}
	if items[0].Bounds().H != 50 {
		t.Errorf("non-stretch row shrank: %d", items[0].Bounds().H)
	}
}

func TestAutoGridContainment(t *testing.T) {
	for _, w := range []int{1152, 712, 372} {
		g := layout.NewAutoGridLayout(220, 16, 16)
		items := leaves(7, 30)
		items[6].Base().SetGridSpan(core.SpanFull)
		root := autoRoot(g, items...)
		sz := g.Measure(root.LayoutInputs(), render.Constraints{MaxW: w})
		root.Layout(render.Rect{W: w, H: sz.H})
		testutil.AssertBoundsContainment(t, root)
	}
}

func TestFixedGridIgnoresSpan(t *testing.T) {
	run := func(span int) []render.Rect {
		g := layout.NewGridLayout(3, 10, 10)
		items := leaves(4, 20)
		items[1].Base().SetGridSpan(span)
		g.Arrange(items, render.Rect{W: 300, H: 200})
		var out []render.Rect
		for _, it := range items {
			out = append(out, it.Bounds())
		}
		return out
	}
	a, b := run(0), run(core.SpanFull)
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("item %d: %v vs %v", i, a[i], b[i])
		}
	}
}
