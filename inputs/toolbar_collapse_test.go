package inputs

import (
	"maps"
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// visibleWidgetIDs snapshots the widgets a caller can see: the laid-out
// children (sections, active compact dropdowns, the ⋮ button) plus the
// member buttons that remain visible inside each group section.
func visibleWidgetIDs(tb *Toolbar) map[string]bool {
	ids := map[string]bool{}
	for _, ch := range tb.Children() {
		ids[ch.ID()] = true
	}
	for _, ch := range tb.AuthoredChildren() {
		if g, ok := ch.(*ButtonGroup); ok {
			for _, b := range groupButtons(g) {
				if b.Base().IsVisible() {
					ids[b.ID()] = true
				}
			}
		}
	}
	return ids
}

func sameIDSet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if !b[id] {
			return false
		}
	}
	return true
}

// TestToolbar_CollapseIndependentOfPreviousLayout pins that a row's fold
// depends only on the width it is given, not on the fold of the previous
// Measure or Layout pass: narrow, wide, narrow must land identically both
// times at the narrow width.
func TestToolbar_CollapseIndependentOfPreviousLayout(t *testing.T) {
	tb, _, _ := sectionBar()
	nat := tb.Measure(render.Constraints{})
	if nat.W <= 0 {
		t.Fatal("natural toolbar width must be positive")
	}
	narrow := nat.W / 3
	wide := nat.W * 2
	h := nat.H

	atNarrow := func() (render.Size, map[string]bool) {
		size := tb.Measure(render.Constraints{MaxW: narrow, MaxH: h})
		tb.Layout(render.Rect{X: 0, Y: 0, W: narrow, H: h})
		return size, visibleWidgetIDs(tb)
	}

	firstSize, firstVis := atNarrow()
	if len(firstVis) == 0 {
		t.Fatal("narrow layout showed no widgets")
	}

	// Widen: the row must expand fully again.
	wideSize := tb.Measure(render.Constraints{MaxW: wide, MaxH: h})
	tb.Layout(render.Rect{X: 0, Y: 0, W: wide, H: h})
	if tb.IsOverflowing() || tb.OverflowCount() != 0 {
		t.Errorf("wide toolbar overflows: spilling=%v, count=%d", tb.IsOverflowing(), tb.OverflowCount())
	}
	for _, d := range tb.compacts {
		if d.Base().IsVisible() {
			t.Error("wide toolbar still shows a compact dropdown")
		}
	}
	for _, ch := range tb.AuthoredChildren() {
		if !ch.Base().IsVisible() {
			t.Errorf("wide toolbar hid section %q", ch.ID())
		}
		if g, ok := ch.(*ButtonGroup); ok {
			for _, b := range groupButtons(g) {
				if !b.Base().IsVisible() {
					t.Errorf("wide toolbar hid member button %q", b.ID())
				}
			}
		}
	}
	if wideSize.W < nat.W {
		t.Errorf("wide measured width = %d, want at least natural %d", wideSize.W, nat.W)
	}

	// Narrow again: same size and same visible widgets as the first narrow pass.
	secondSize, secondVis := atNarrow()
	if secondSize != firstSize {
		t.Errorf("narrow measure changed after a wide pass: got %v, want %v", secondSize, firstSize)
	}
	if !sameIDSet(firstVis, secondVis) {
		t.Errorf("narrow visible widgets changed after a wide pass:\nfirst  = %v\nsecond = %v", sortedIDs(firstVis), sortedIDs(secondVis))
	}
}

func sortedIDs(ids map[string]bool) []string {
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// The row is fitted on every frame. One that folds as it did marks nothing, or the
// window would repaint forever, and measuring, at whatever width, changes nothing.
func TestToolbar_FoldedRowGoesQuiet(t *testing.T) {
	tb, _, _ := sectionBar()
	nat := tb.Measure(render.Constraints{})
	frame := func(w int) {
		tb.Measure(render.Constraints{})
		tb.Measure(render.Constraints{MaxW: w, MaxH: nat.H})
		tb.Layout(render.Rect{W: w, H: nat.H})
	}
	for _, w := range []int{nat.W / 3, nat.W / 2, nat.W * 2} {
		frame(w)
		shown := visibleWidgetIDs(tb)
		at := core.FrameGeneration()
		for range 5 {
			frame(w)
		}
		if n := core.FrameGeneration() - at; n != 0 {
			t.Errorf("width %d: %d marks in five frames that change nothing", w, n)
		}
		if got := visibleWidgetIDs(tb); !maps.Equal(got, shown) {
			t.Errorf("width %d: the row changed from %v to %v", w, shown, got)
		}
	}
	at := core.FrameGeneration()
	frame(nat.W / 3)
	if core.FrameGeneration() == at {
		t.Error("a new fold marks nothing, so it would not be painted")
	}
}
