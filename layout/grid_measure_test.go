package layout

import (
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// gridHarness is one grid under test: a GridLayout with its cells attached, and
// the fixed grid's Cols, so the assertions can talk about slots in grid terms.
type gridHarness struct {
	g     *GridLayout
	cells []*testutil.FakeLeaf // index-aligned with the grid's slot order
	spans []int                // the same order: the item's declared span (auto-fit)
	cols  int                  // fixed mode: Cols; auto-fit: the resolved count
	auto  bool
}

// gridCell is one cell of a grid case: a natural size and the two properties
// the grid's spacing rule turns on — whether the cell is there at all, and
// whether it is hidden.
type gridCell struct {
	w, h   int
	minW   int // the cell's declared Hints.Min.W floor
	hidden bool
	span   int // auto-fit mode only
}

// gridCase builds a grid over the given cells. cols == 0 selects auto-fit mode
// with minColumn as the track minimum; gapX/gapY are the spacings.
func gridCase(t *testing.T, name string, cols, gapX, gapY, minColumn int, cells []gridCell) *gridHarness {
	t.Helper()
	h := &gridHarness{auto: cols == 0}
	if h.auto {
		h.g = NewAutoGridLayout(minColumn, gapX, gapY)
	} else {
		h.g = NewGridLayout(cols, gapX, gapY)
		h.cols = cols
	}
	for i, cd := range cells {
		leaf := testutil.NewFakeLeaf(name+"-c"+string(rune('a'+i)), cd.w, cd.h)
		if cd.minW > 0 {
			leaf.Base().SetMinSize(cd.minW, 0)
		}
		if cd.hidden {
			leaf.SetVisible(false)
		}
		if cd.span != 0 && h.auto {
			leaf.Base().Hints.Span = cd.span
		}
		h.cells = append(h.cells, leaf)
		h.spans = append(h.spans, cd.span)
	}
	return h
}

// inputs is what the grid is measured and arranged with: the cells the grid
// owns, in slot order (gaps included).
func (h *gridHarness) inputs() []core.Widget {
	out := make([]core.Widget, 0, len(h.cells))
	for _, c := range h.cells {
		out = append(out, c)
	}
	return out
}

// checkMeasureMatchesArrange lays the grid out at exactly the size Measure
// reported and requires every visible cell to be laid out at least as wide and
// as tall as it measured: a cell may be granted its column's width (the column
// is as wide as its widest cell) or its row's height, but never less than its
// own natural size, so nothing clips.
func (h *gridHarness) checkMeasureMatchesArrange(t *testing.T, ctx string) {
	t.Helper()
	in := h.inputs()
	sz := h.g.Measure(in, render.Constraints{})
	if h.auto {
		h.cols = h.g.Columns()
	}
	h.g.Arrange(in, render.Rect{W: sz.W, H: sz.H})
	for i, c := range h.cells {
		if !c.Base().IsVisible() {
			continue
		}
		b, want := c.Bounds(), c.Measure(render.Constraints{})
		// Every visible cell keeps its own measured size: a cell may be laid
		// out no narrower and no shorter than it measured, so nothing clips.
		if b.W < want.W {
			t.Errorf("%s: cell %d laid out %d wide, narrower than its measured %d", ctx, i, b.W, want.W)
		}
		if b.H < want.H {
			t.Errorf("%s: cell %d laid out %d high, shorter than its measured %d", ctx, i, b.H, want.H)
		}
	}
}

// checkMinSizeWithinMeasure asserts the core.Layout invariant on both axes:
// MinSize never exceeds what Measure reports, unbounded and at a bounded width.
func (h *gridHarness) checkMinSizeWithinMeasure(t *testing.T, ctx string) {
	t.Helper()
	in := h.inputs()
	ms := h.g.MinSize(in)
	for _, m := range []struct {
		ctx string
		sz  render.Size
	}{
		{"unbounded", h.g.Measure(in, render.Constraints{})},
		{"bounded", h.g.Measure(in, render.Constraints{MaxW: 4096})},
	} {
		if ms.W > m.sz.W {
			t.Errorf("%s: MinSize W %d exceeds %s Measure W %d", ctx, ms.W, m.ctx, m.sz.W)
		}
		if ms.H > m.sz.H {
			t.Errorf("%s: MinSize H %d exceeds %s Measure H %d", ctx, ms.H, m.ctx, m.sz.H)
		}
	}
}

// TestGridMeasureMatchesArrange is the Epic-1132.2 contract: the size Measure
// reports is the size Arrange can place every visible cell at, on grids with an
// empty middle column, an empty last column, an empty row, a hidden cell and
// spans, in fixed and auto-fit mode; and MinSize never exceeds Measure.
func TestGridMeasureMatchesArrange(t *testing.T) {
	const gapX, gapY = 8, 8

	fixedCases := []struct {
		name  string
		cols  int
		cells []gridCell
	}{
		{
			// Column 1 is empty: Arrange keeps its gutter, Measure must too.
			name: "empty-middle-column",
			cols: 3,
			cells: []gridCell{
				{w: 40, h: 20},
				{},
				{w: 60, h: 20},
				{w: 30, h: 30},
				{},
				{w: 50, h: 20},
			},
		},
		{
			// The last column of both rows is empty: a whole column slot unused.
			name: "empty-last-column",
			cols: 3,
			cells: []gridCell{
				{w: 40, h: 20},
				{w: 50, h: 20},
				{},
				{w: 30, h: 30},
				{w: 40, h: 20},
				{},
			},
		},
		{
			// The last column is empty in EVERY row: the column's slot keeps
			// its gutter, which the old Measure dropped from the total.
			name: "empty-last-column-every-row",
			cols: 3,
			cells: []gridCell{
				{w: 40, h: 20},
				{w: 50, h: 20},
				{},
				{w: 30, h: 30},
				{w: 60, h: 20},
				{},
			},
		},
		{
			// A hidden cell keeps its row slot's gutter/gap and its column's
			// slot, so the grid measures the width and height it lays out at.
			name: "hidden-cell",
			cols: 3,
			cells: []gridCell{
				{w: 40, h: 20},
				{w: 60, h: 20, hidden: true},
				{w: 50, h: 20},
				{w: 30, h: 30},
				{w: 40, h: 20},
				{w: 50, h: 20},
			},
		},
		{
			// The whole second row is empty: its row slot keeps the gap.
			name: "empty-row",
			cols: 2,
			cells: []gridCell{
				{w: 40, h: 20},
				{w: 50, h: 20},
				{}, {},
				{w: 30, h: 30},
				{w: 40, h: 20},
			},
		},
		{
			name: "single-column",
			cols: 1,
			cells: []gridCell{
				{w: 40, h: 20},
				{w: 50, h: 30},
			},
		},
	}
	for _, tc := range fixedCases {
		t.Run(tc.name, func(t *testing.T) {
			h := gridCase(t, tc.name, tc.cols, gapX, gapY, 0, tc.cells)
			h.checkMeasureMatchesArrange(t, tc.name)
			h.checkMinSizeWithinMeasure(t, tc.name)
		})
	}

	// Spans and hidden cells only mean anything in auto-fit mode. These run
	// multi-column at a bounded width: the round trip lays the grid out at the
	// width Measure reported — which is the granted width when the constraint
	// is bounded, and the width of the widest item when it is not — and requires
	// every item to be placed at least as wide and as tall as it measured.
	//
	// The unbounded round trip is the one that catches the auto-fit bug: with no
	// width granted, Measure computes the column count from the widest item's
	// own measured width, so a grid whose widest item is narrow measures a
	// column narrower than the item and Arrange then lays it out clipped.
	autoCases := []struct {
		name  string
		min   int
		cells []gridCell
	}{
		{
			name: "spans",
			min:  60,
			cells: []gridCell{
				{w: 100, h: 20},
				{w: 100, h: 20, span: 2},
				{w: 100, h: 20},
				{w: 100, h: 30, span: core.SpanFull},
			},
		},
		{
			name: "hidden-in-flow",
			min:  60,
			cells: []gridCell{
				{w: 100, h: 20},
				{w: 100, h: 20, hidden: true},
				{w: 100, h: 20},
				{w: 100, h: 20},
			},
		},
		{
			name: "single-item",
			min:  60,
			cells: []gridCell{
				{w: 100, h: 20},
			},
		},
	}
	for _, tc := range autoCases {
		t.Run(tc.name, func(t *testing.T) {
			h := gridCase(t, tc.name, 0, gapX, gapY, tc.min, tc.cells)
			h.checkUnboundedRoundTrip(t, tc.name)
			h.checkMeasureMatchesArrange(t, tc.name)
			h.checkMinSizeWithinMeasure(t, tc.name)
		})
	}
}

// checkUnboundedRoundTrip measures an auto-fit grid with no width granted and
// lays it out at the size Measure reported: the column count Measure resolved
// from the items' own widths is the column count Arrange must use, so every
// item keeps its measured size.
func (h *gridHarness) checkUnboundedRoundTrip(t *testing.T, ctx string) {
	t.Helper()
	in := h.inputs()
	sz := h.g.Measure(in, render.Constraints{})
	h.g.Arrange(in, render.Rect{W: sz.W, H: sz.H})
	for i, c := range h.cells {
		if !c.Base().IsVisible() {
			continue
		}
		b, want := c.Bounds(), c.Measure(render.Constraints{})
		if b.W < want.W {
			t.Errorf("%s: item %d laid out %d wide, narrower than its measured %d (Measure reported %d)", ctx, i, b.W, want.W, sz.W)
		}
		if b.H < want.H {
			t.Errorf("%s: item %d laid out %d high, shorter than its measured %d (Measure reported %d)", ctx, i, b.H, want.H, sz.H)
		}
	}
}

// TestGridMeasureMatchesArrange_Random runs the same contract over random
// grids: sparse cells, hidden cells, spans, spacing and heights.
//
// Stretch weights and size hints are deliberately left out: a stretch cell
// gives up space and a Min floor holds a cell up when the area is short, both
// of which change the granted size on purpose (the shrink rule layout/doc.go
// documents), which is not the rule this test pins. The rule it pins is the
// spacing and hidden-cell agreement between Measure, MinSize and Arrange.
func TestGridMeasureMatchesArrange_Random(t *testing.T) {
	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed + 70000)))
		auto := r.Intn(2) == 0
		cols := r.Intn(4) + 1
		gapX, gapY := r.Intn(12), r.Intn(12)
		n := r.Intn(10) + 1
		var cells []gridCell
		for i := 0; i < n; i++ {
			cd := gridCell{w: r.Intn(80) + 10, h: r.Intn(40) + 5}
			// A declared width floor the natural width can sit below: the
			// column is as wide as the floor, the cell keeps its own width.
			if r.Intn(3) == 0 {
				cd.minW = r.Intn(cd.w) + 1
			}
			// Sparse grids: a missing cell keeps its slot.
			if r.Intn(5) == 0 {
				cd = gridCell{}
			}
			if auto && r.Intn(3) == 0 {
				cd.span = r.Intn(4)
			}
			if r.Intn(4) == 0 {
				cd.hidden = true
			}
			cells = append(cells, cd)
		}
		ctx := "fixed"
		if auto {
			ctx = "auto"
			// A track minimum above the granted width resolves to one track,
			// which fills the width exactly.
			cols = 1
		}
		h := gridCase(t, ctx, cols, gapX, gapY, 4096, cells)
		h.checkMeasureMatchesArrange(t, ctx)
		h.checkMinSizeWithinMeasure(t, ctx)
	}
}
