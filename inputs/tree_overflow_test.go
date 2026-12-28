package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bigTree builds a Tree with enough rows to overflow any sane viewport.
func bigTree(rows int) *Tree {
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "State"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		return NewLabel(n.Label+"-"+strconv.Itoa(col), n.Label)
	}
	items := make([]Row, 0, rows)
	for i := 0; i < rows; i++ {
		items = append(items, Row{Key: RowKey("row" + strconv.Itoa(i)), Label: "row " + strconv.Itoa(i)})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	return tt
}

// TestTree_OverflowVisible_MeasuresToContent pins the default: a Tree with no
// Overflow set still reports its full content height, so an ancestor grows (or
// scrolls) to fit it. This is the contract FileExplorer and the dropdown list
// depend on — they drive ScrollY themselves — so it must not change. A fresh
// Tree is at OverflowDefault, which resolves to Visible when no height bound
// is set (bigTree sets none).
func TestTree_OverflowVisible_MeasuresToContent(t *testing.T) {
	tt := bigTree(50)
	got := tt.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	if got.H <= 200 {
		t.Errorf("Measure.H = %d under MaxH 200; an OverflowVisible Tree must report its full content height", got.H)
	}
}

// TestTree_OverflowAuto_AbsorbsHeight is the whole point of the feature: a
// scrolling Tree keeps the height it was granted instead of pushing its content
// extent up to the parent, so the page around it stops growing.
func TestTree_OverflowAuto_AbsorbsHeight(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	got := tt.Measure(render.Constraints{MaxW: 400, MaxH: 200})
	if got.H > 200 {
		t.Errorf("Measure.H = %d, want <= 200 — a scrolling axis must absorb its overflow", got.H)
	}
}

// TestTree_OverflowAuto_WheelScrollsRows walks the wheel through the full range:
// it moves the rows, mirrors onto ScrollY (the field the rest of the geometry
// reads), clamps at the bottom, and clamps back to 0 at the top.
func TestTree_OverflowAuto_WheelScrollsRows(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	bodyTop0 := tt.bodyTop()
	ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3}
	tt.OnWheel(ev)
	if !ev.Handled {
		t.Error("wheel over a scrollable Tree was not consumed")
	}
	if tt.ScrollY <= 0 {
		t.Errorf("ScrollY = %d after scrolling down, want > 0", tt.ScrollY)
	}
	if _, y := tt.ScrollOffset(); y != tt.ScrollY {
		t.Errorf("ScrollOffset y = %d but ScrollY = %d; the two representations drifted", y, tt.ScrollY)
	}
	if tt.bodyTop() >= bodyTop0 {
		t.Errorf("bodyTop did not move up: %d -> %d", bodyTop0, tt.bodyTop())
	}

	// Run to the bottom; the offset must stop at content - viewport.
	for i := 0; i < 200; i++ {
		tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3})
	}
	maxScroll := tt.TotalRowsHeight() - tt.bodyViewport().H
	if tt.ScrollY != maxScroll {
		t.Errorf("ScrollY at the bottom = %d, want %d (content - viewport)", tt.ScrollY, maxScroll)
	}

	// At the end of the range the wheel must NOT be consumed, so an outer
	// scroll takes over instead of the table trapping the gesture.
	end := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3}
	tt.OnWheel(end)
	if end.Handled {
		t.Error("wheel at the bottom of the range was consumed; it must bubble to an outer scroll")
	}

	// And back to the top.
	for i := 0; i < 200; i++ {
		tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: 3})
	}
	if tt.ScrollY != 0 {
		t.Errorf("ScrollY back at the top = %d, want 0", tt.ScrollY)
	}
}

// TestTree_OverflowVisible_IgnoresWheel keeps the default inert: a Tree whose
// host drives ScrollY must not also scroll itself, or the two fight.
func TestTree_OverflowVisible_IgnoresWheel(t *testing.T) {
	tt := bigTree(50)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	tt.ScrollY = 40 // as a host would set it

	ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3}
	tt.OnWheel(ev)
	if ev.Handled {
		t.Error("wheel was consumed by an OverflowVisible Tree; the host owns scrolling")
	}
	if tt.ScrollY != 40 {
		t.Errorf("ScrollY = %d, want the host's 40 left untouched", tt.ScrollY)
	}
}

// TestTree_OverflowAuto_ReservesGutter pins that the vertical bar takes its
// width out of the content rather than painting over the last column — the
// failure mode would be a column's text disappearing under the thumb.
func TestTree_OverflowAuto_ReservesGutter(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	const width = 400
	tt.Layout(render.Rect{X: 0, Y: 0, W: width, H: 200})

	if !tt.showVBar {
		t.Fatal("vertical scrollbar not shown for 50 rows in a 200px viewport")
	}
	gutter := theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW())
	if got, want := tt.coreBounds().W, width-gutter; got != want {
		t.Errorf("coreBounds W = %d, want %d (width less the %dpx gutter)", got, want, gutter)
	}
	total := tt.TotalColumnsWidth()
	if total > width-gutter {
		t.Errorf("columns total %d exceeds the %d available beside the scrollbar", total, width-gutter)
	}
}

// TestTree_OverflowAuto_NoBarWhenContentFits keeps OverflowAuto honest: a short
// table reserves nothing and looks exactly like a plain one (no dead gutter).
func TestTree_OverflowAuto_NoBarWhenContentFits(t *testing.T) {
	tt := bigTree(2)
	tt.OverflowY = OverflowAuto
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	if tt.showVBar {
		t.Error("vertical scrollbar shown though 2 rows fit in a 400px viewport")
	}
	if got := tt.gutterW(); got != 0 {
		t.Errorf("gutterW = %d with no bar showing, want 0", got)
	}
	if got, want := tt.coreBounds().W, 400; got != want {
		t.Errorf("coreBounds W = %d, want the full %d", got, want)
	}
}

// TestTree_OverflowScroll_AlwaysReservesGutter separates Scroll from Auto: the
// gutter is permanent, so a table that gains rows doesn't reflow its columns.
func TestTree_OverflowScroll_AlwaysReservesGutter(t *testing.T) {
	tt := bigTree(2)
	tt.OverflowY = OverflowScroll
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	if !tt.showVBar {
		t.Error("OverflowScroll must reserve the bar even when the content fits")
	}
	if got, want := tt.gutterW(), theme.Active().Tokens.ScrollbarGutter(tt.scrollBarW()); got != want {
		t.Errorf("gutterW = %d, want %d", got, want)
	}
}

// TestTree_SetScrollOffset_Clamps guards the programmatic entry point against
// scrolling past the end — the clamping ScrollY leaves to the caller under
// OverflowVisible is the Tree's own job once it owns the scroll.
func TestTree_SetScrollOffset_Clamps(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	tt.SetScrollOffset(0, 1<<20)
	maxScroll := tt.TotalRowsHeight() - tt.bodyViewport().H
	if tt.ScrollY != maxScroll {
		t.Errorf("ScrollY after an over-large SetScrollOffset = %d, want clamped to %d", tt.ScrollY, maxScroll)
	}
	tt.SetScrollOffset(0, -500)
	if tt.ScrollY != 0 {
		t.Errorf("ScrollY after a negative SetScrollOffset = %d, want clamped to 0", tt.ScrollY)
	}
}
