package dispatch_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestHitTest_TabStripOverScrolledContent is an integration regression for
// the scroll/tab bug: a TabView whose active page is a ScrollArea holding
// content taller than the area. When the user has scrolled the body down,
// the content's layout bounds extend above the scroll area's edge. The
// pre-fix hitTest descended into the ScrollArea without confirming the
// ScrollArea's own bounds contained the cursor, so a click on the tab
// strip would land on the scrolled content beneath it.
//
// Reverting the parent-bounds guard at the top of hitTest (see
// glimmer/system/dispatcher.go) makes the strip-click case here return the
// scrolled content instead of a tab button.
func TestHitTest_TabStripOverScrolledContent(t *testing.T) {
	// Tall content: 500px high inside a 200x200 area, so a 100px scroll
	// puts the content's top at Y = stripBottom - 100 = -68 from the
	// TabView origin (well above the strip).
	tallContent := testutil.NewFakeLeaf("body", 200, 500)

	scroll := inputs.NewContainer("scroll")
	scroll.OverflowY = inputs.OverflowAuto
	scroll.AddChild(tallContent)

	tv := inputs.NewTabView("tabs")
	tv.AddTab("First", scroll)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	// Scroll the body down by 100 pixels and re-Layout so the content's
	// bounds reflect the new offsetY (SetScrollOffset alone updates the
	// scroll state but doesn't reposition the laid-out content — the
	// dispatcher's wheel handler triggers relayoutContent; we mimic that
	// here with a fresh Layout from the top of the tree).
	scroll.ScrollTo(0, 100)
	tv.Layout(tv.Bounds())

	// Sanity-check the scenario: tallContent's bounds should now extend
	// above the scroll area's top edge.
	if got := tallContent.Bounds().Y; got >= scroll.Bounds().Y {
		t.Fatalf("test setup: expected scrolled content's Y (%d) to be above scroll area's Y (%d)",
			got, scroll.Bounds().Y)
	}

	// Click on the tab strip (StripHeight defaults to 32; click at y=16).
	stripPoint := render.Point{X: 30, Y: 16}
	hit := dispatch.HitTest(tv, stripPoint)
	if hit == nil {
		t.Fatalf("hitTest at strip y=16 returned nil; expected a tab button or the TabView itself")
	}
	if hit == tallContent {
		t.Fatalf("hitTest at strip y=16 returned the scrolled content %q — the parent-bounds guard is missing",
			hit.ID())
	}
	// The click should land on something on the strip's chain, never the
	// scrolled body or its descendants. Walk the chain back up: every
	// ancestor must be the TabView, the strip group, or a tab button —
	// not the ScrollArea.
	for w := hit; w != nil; w = w.Parent() {
		if w == scroll || w == tallContent {
			t.Fatalf("hitTest at strip y=16 reached %q via ancestor chain through scroll/tallContent — strip click leaked to body",
				hit.ID())
		}
	}

	// Click squarely on the body inside the visible scroll area. With
	// offsetY=100 and StripHeight=32, the visible body region is y=32..200
	// on screen. A click at y=100 should land on the scrolled content.
	bodyPoint := render.Point{X: 100, Y: 100}
	hit = dispatch.HitTest(tv, bodyPoint)
	if hit != tallContent {
		t.Fatalf("hitTest at body y=100 returned %v, want the scrolled content", hit)
	}
}
