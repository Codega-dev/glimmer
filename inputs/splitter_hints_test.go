package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

const splitArea = 800 // split-axis extent used by the hint tests

// newHintSplitter builds an 800-wide vertical splitter with two fake-leaf
// panes, laid out, and returns it plus the panes.
func newHintSplitter(t *testing.T) (*Splitter, *testutil.FakeLeaf, *testutil.FakeLeaf) {
	t.Helper()
	sp := NewSplitter("sp", SplitterVertical)
	sp.HandleMult = float64(6) / 4
	first := testutil.NewFakeLeaf("first", 50, 50)
	second := testutil.NewFakeLeaf("second", 50, 50)
	sp.SetChildren(first, second)
	sp.Layout(render.Rect{X: 0, Y: 0, W: splitArea, H: 600})
	return sp, first, second
}

// TestSplitter_FixedSecondPane_Honored confirms a pane pinned to a fixed width
// keeps that width and the other pane flexes to fill — the "fix the right side"
// case. Ratio is ignored.
func TestSplitter_FixedSecondPane_Honored(t *testing.T) {
	sp, first, second := newHintSplitter(t)
	second.SetFixedSize(250, 0)
	sp.Layout(sp.Bounds())

	if got := second.Bounds().W; got != 250 {
		t.Errorf("fixed second pane W = %d, want 250", got)
	}
	wantFirst := splitArea - sp.handleExtent() - 250
	if got := first.Bounds().W; got != wantFirst {
		t.Errorf("flexible first pane W = %d, want %d (fills the remainder)", got, wantFirst)
	}
}

// TestSplitter_FixedFirstPane_Honored is the mirror: a fixed first pane pins
// the left, the right flexes.
func TestSplitter_FixedFirstPane_Honored(t *testing.T) {
	sp, first, second := newHintSplitter(t)
	first.SetFixedSize(200, 0)
	sp.Layout(sp.Bounds())

	if got := first.Bounds().W; got != 200 {
		t.Errorf("fixed first pane W = %d, want 200", got)
	}
	wantSecond := splitArea - sp.handleExtent() - 200
	if got := second.Bounds().W; got != wantSecond {
		t.Errorf("flexible second pane W = %d, want %d", got, wantSecond)
	}
}

// TestSplitter_ExplicitRatio_StillGoverns confirms an explicit Ratio drives the
// split when neither pane is fixed (unchanged behavior).
func TestSplitter_ExplicitRatio_StillGoverns(t *testing.T) {
	sp, first, second := newHintSplitter(t)
	sp.Ratio = 0.25
	sp.Layout(sp.Bounds())

	// first ≈ 25% of the area; allow the half-handle straddle.
	if got := first.Bounds().W; got < 190 || got > 200 {
		t.Errorf("first pane W = %d, want ~197 (Ratio 0.25)", got)
	}
	if first.Bounds().W >= second.Bounds().W {
		t.Errorf("at Ratio 0.25 the first pane (%d) should be smaller than the second (%d)",
			first.Bounds().W, second.Bounds().W)
	}
}

// TestSplitter_AutoRatio_SeedsFromPreferred confirms that with Ratio==0 (auto)
// and no fixed pane, the split derives from the children's preferred sizes
// instead of a forced 50/50 — "take what the children suggest as the start."
func TestSplitter_AutoRatio_SeedsFromPreferred(t *testing.T) {
	sp, first, second := newHintSplitter(t)
	if sp.Ratio != 0 {
		t.Fatalf("default Ratio = %v, want 0 (auto)", sp.Ratio)
	}
	first.SetPreferredSize(300, 0)  // 3x
	second.SetPreferredSize(100, 0) // 1x
	sp.Layout(sp.Bounds())

	// Expect roughly a 3:1 split (300:100), not 50/50.
	if first.Bounds().W <= second.Bounds().W {
		t.Errorf("auto split did not follow preferred: first=%d second=%d (want first >> second)",
			first.Bounds().W, second.Bounds().W)
	}
	ratio := float64(first.Bounds().W) / float64(first.Bounds().W+second.Bounds().W)
	if ratio < 0.70 || ratio > 0.80 {
		t.Errorf("auto split fraction = %.2f, want ~0.75 (preferred 300:100)", ratio)
	}
}

// TestSplitter_DragResizesFixedPane confirms a fixed pane stays draggable: the
// handle drag rewrites that pane's fixed extent (rather than Ratio), so a fixed
// sidebar can still be dragged wider/narrower.
func TestSplitter_DragResizesFixedPane(t *testing.T) {
	sp, _, second := newHintSplitter(t)
	second.SetFixedSize(250, 0)
	sp.Layout(sp.Bounds())

	// Drag the boundary to x=500: the second pane should become ~the space to
	// the right of the handle, and its FIXED hint must be the one rewritten.
	sp.dragBoundaryTo(render.Point{X: 500, Y: 300})
	sp.Layout(sp.Bounds())

	wantSecond := splitArea - sp.handleExtent() - (500 - sp.handleExtent()/2) // 800-6-497 = 297
	if got := second.Base().Hints.Min.W; got != wantSecond || second.Base().Hints.Max.W != wantSecond {
		t.Errorf("drag should rewrite the fixed pane's extent to %d, got Min=%d Max=%d",
			wantSecond, second.Base().Hints.Min.W, second.Base().Hints.Max.W)
	}
	if sp.Ratio != 0 {
		t.Errorf("dragging a fixed pane must not touch Ratio, got %v", sp.Ratio)
	}
	if got := second.Bounds().W; got != wantSecond {
		t.Errorf("second pane W after drag = %d, want %d", got, wantSecond)
	}
}

// TestSplitter_CurrentRatioAndHasFixedPane covers the inspector accessors.
func TestSplitter_CurrentRatioAndHasFixedPane(t *testing.T) {
	sp, _, second := newHintSplitter(t)
	if sp.HasFixedPane() {
		t.Error("no pane is fixed yet")
	}
	// Auto split with equal (zero) preferred falls back to ~0.5.
	if r := sp.CurrentRatio(); r < 0.45 || r > 0.55 {
		t.Errorf("CurrentRatio (auto, no preferred) = %.2f, want ~0.5", r)
	}
	second.SetFixedSize(200, 0)
	sp.Layout(sp.Bounds())
	if !sp.HasFixedPane() {
		t.Error("HasFixedPane should be true once the second pane is fixed")
	}
}
