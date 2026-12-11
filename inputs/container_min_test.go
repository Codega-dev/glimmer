package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestContainer_WrappedChildKeepsItsMin is the regression for a widget being
// crushed far below the Hints.Min it owns simply because it sat inside a plain
// Container. A greedy stretch sibling made the column overflow, the shrink pass
// clamped every child at its Hints.Min — which was 0 for the wrapping
// containers, since they aggregated nothing from their children — and the
// ComboBox inside came out at 10px against its own 44px minimum, its chevron
// escaping the trigger.
func TestContainer_WrappedChildKeepsItsMin(t *testing.T) {
	root := NewContainer("root")
	root.SetLayout(layout.NewVerticalLayout(0))
	root.SetStretch(1, 1)

	// Greedy sibling: stretches, and wants far more height than the root gets,
	// so the column runs the shrink pass rather than the stretch pass.
	greedy := testutil.NewFakeLeaf("greedy", 100, 2000)
	greedy.SetStretch(1, 1)
	root.AddChild(greedy)

	panel := NewContainer("panel")
	panel.SetLayout(layout.NewVerticalLayout(8))
	panel.SetStretch(1, 0)

	scope := NewComboBox("scope", []string{"general", "page", "widget"})
	row := NewContainer("row")
	row.SetLayout(layout.NewHorizontalLayout(8))
	row.SetStretch(1, 0)
	row.AddChild(scope)
	panel.AddChild(row)
	root.AddChild(panel)

	var w core.Widget = root
	w.Measure(render.Constraints{MaxW: 520, MaxH: 620})
	w.Layout(render.Rect{X: 0, Y: 0, W: 520, H: 620})

	comboMin := scope.Base().Hints.Min.H
	if comboMin <= 0 {
		t.Fatalf("ComboBox published no intrinsic min (%d); the widget half of the contract regressed", comboMin)
	}
	if got := scope.Bounds().H; got < comboMin {
		t.Errorf("ComboBox laid out at %dpx, below the %dpx min it owns — a shrinking parent crushed it", got, comboMin)
	}

	// The wrapping containers must carry a floor of their own, or there is
	// nothing for the next shrink pass up the tree to clamp against.
	rowMin := row.Base().Hints.Min.H
	if rowMin < comboMin {
		t.Errorf("row Hints.Min.H = %d, want >= the %dpx its child needs (plus padding)", rowMin, comboMin)
	}
	if panelMin := panel.Base().Hints.Min.H; panelMin < rowMin {
		t.Errorf("panel Hints.Min.H = %d, want >= the row's %d — the floor must keep propagating up", panelMin, rowMin)
	}
	if got := row.Bounds().H; got < rowMin {
		t.Errorf("row laid out at %dpx, below its own %dpx min", got, rowMin)
	}

	testutil.AssertBoundsContainment(t, root)
}

// TestContainer_ContentMinTracksContent guards the re-derivation: the content
// floor is recomputed each Measure rather than ratcheted into Hints.Min, so a
// container whose tall child goes away can shrink again.
func TestContainer_ContentMinTracksContent(t *testing.T) {
	tall := testutil.NewFakeLeaf("tall", 40, 40)
	tall.SetMinSize(40, 300)
	short := testutil.NewFakeLeaf("short", 40, 40)
	short.SetMinSize(40, 20)

	host := NewContainer("host")
	host.variant = theme.ContainerPlain // chrome-free: no padding to offset the math
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(tall)
	host.AddChild(short)

	host.Measure(render.Constraints{})
	if got := host.Base().Hints.Min.H; got != 320 {
		t.Fatalf("aggregated min = %d, want 320 (300 + 20)", got)
	}

	host.RemoveChild(tall)
	host.Measure(render.Constraints{})
	if got := host.Base().Hints.Min.H; got != 20 {
		t.Errorf("after removing the tall child, min = %d, want 20 — the derived floor ratcheted", got)
	}

	// A hidden child contributes nothing either: VisibleChildren gates the
	// aggregation the same way it gates Measure.
	short.SetVisible(false)
	host.Measure(render.Constraints{})
	if got := host.Base().Hints.Min.H; got != 0 {
		t.Errorf("with every child hidden, min = %d, want 0", got)
	}
}

// TestContainer_AuthoredMinSurvivesAggregation checks the derived floor never
// erases a min the caller set (openfiledialog and uml.Card both rely on
// SetMinSize on a container), and never overrides a fixed size.
func TestContainer_AuthoredMinSurvivesAggregation(t *testing.T) {
	authored := NewContainer("authored")
	authored.variant = theme.ContainerPlain
	authored.SetLayout(layout.NewVerticalLayout(0))
	authored.AddChild(testutil.NewFakeLeaf("small", 10, 10))
	authored.SetMinSize(200, 150)

	authored.Measure(render.Constraints{})
	if got := authored.Base().Hints.Min; got.W != 200 || got.H != 150 {
		t.Errorf("authored min = %+v, want 200x150 — content aggregation must not lower it", got)
	}

	// Re-measuring keeps it: the second pass must not mistake its own published
	// value for a caller's write, nor drop the caller's.
	authored.Measure(render.Constraints{})
	if got := authored.Base().Hints.Min; got.W != 200 || got.H != 150 {
		t.Errorf("authored min after second Measure = %+v, want 200x150", got)
	}

	// A later SetMinSize wins over the earlier derived value.
	authored.SetMinSize(0, 40)
	authored.Measure(render.Constraints{})
	if got := authored.Base().Hints.Min.H; got != 40 {
		t.Errorf("min after re-authoring = %d, want 40", got)
	}

	fixed := NewContainer("fixed")
	fixed.variant = theme.ContainerPlain
	fixed.SetLayout(layout.NewVerticalLayout(0))
	big := testutil.NewFakeLeaf("big", 500, 500)
	big.SetMinSize(500, 500)
	fixed.AddChild(big)
	fixed.SetFixedSize(120, 90)

	size := fixed.Measure(render.Constraints{})
	if got := fixed.Base().Hints.Min; got.W != 120 || got.H != 90 {
		t.Errorf("fixed-size container min = %+v, want 120x90 — a derived floor must not unpin a fixed size", got)
	}
	// ...and it keeps exactly its fixed size: the 500x500 content no longer
	// comes back through Measure's put-back (Plan 707).
	if size.W != 120 || size.H != 90 {
		t.Errorf("fixed-size container Measure = %+v, want 120x90", size)
	}
}

// TestContainer_ScrollingAxisAbsorbsContentMin: a scroll/clip axis exists
// precisely to be smaller than its content, so it must not publish the
// content's floor upward.
func TestContainer_ScrollingAxisAbsorbsContentMin(t *testing.T) {
	scroller := NewContainer("scroller")
	scroller.variant = theme.ContainerPlain
	scroller.SetLayout(layout.NewVerticalLayout(0))
	scroller.OverflowY = OverflowScroll
	tall := testutil.NewFakeLeaf("tall", 40, 40)
	tall.SetMinSize(40, 400)
	scroller.AddChild(tall)

	scroller.Measure(render.Constraints{MaxW: 200, MaxH: 100})
	min := scroller.Base().Hints.Min
	if min.H != 0 {
		t.Errorf("scrolling container min.H = %d, want 0 — the scroll axis absorbs its content's floor", min.H)
	}
	if min.W < 40 {
		t.Errorf("min.W = %d, want >= 40 — the non-absorbing axis still publishes its floor", min.W)
	}
}
