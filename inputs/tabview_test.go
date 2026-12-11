package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func newTabPage(id string) core.Widget { return core.NewBaseWidget(id) }

func TestTabView_AddTabGrowsBadgeSlot(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	if got := tv.TabBadge(0); got != nil {
		t.Errorf("new tab should have nil badge, got %v", got)
	}
	if got := tv.TabBadge(1); got != nil {
		t.Errorf("second tab should have nil badge, got %v", got)
	}
}

func TestTabView_SetTabBadgeAndTabBadgeRoundTrip(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	b := NewBadge("b0")
	tv.SetTabBadge(0, b)
	if got := tv.TabBadge(0); got != b {
		t.Errorf("expected to read back the badge we set, got %v", got)
	}
	tv.SetTabBadge(0, nil)
	if got := tv.TabBadge(0); got != nil {
		t.Errorf("expected nil after clearing, got %v", got)
	}
}

func TestTabView_RemoveTabShrinksBadgesInLockstep(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	tv.AddTab("C", newTabPage("c"))

	bA := NewBadge("ba")
	bB := NewBadge("bb")
	bC := NewBadge("bc")
	tv.SetTabBadge(0, bA)
	tv.SetTabBadge(1, bB)
	tv.SetTabBadge(2, bC)

	// Remove the middle tab. Indices 0 and 1 should now correspond to the
	// originally-A and originally-C badges; the badge slice must have
	// shrunk in lockstep with the buttons.
	tv.RemoveTab(1)

	if tv.Stack().Count() != 2 {
		t.Fatalf("expected 2 pages after remove, got %d", tv.Stack().Count())
	}
	if got := tv.TabBadge(0); got != bA {
		t.Errorf("badge[0] should still be A's, got %v", got)
	}
	if got := tv.TabBadge(1); got != bC {
		t.Errorf("badge[1] should be C's after middle removal, got %v", got)
	}
}

func TestTabView_SetTabBadgeOutOfRangeIsNoOp(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	// Should not panic.
	tv.SetTabBadge(99, NewBadge("ghost"))
	tv.SetTabBadge(-1, NewBadge("ghost"))
	if got := tv.TabBadge(99); got != nil {
		t.Errorf("out-of-range read must be nil, got %v", got)
	}
}

func TestTabView_ClosableCreatesCloseButtons(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable = true
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	if tv.closeButtons[0] == nil {
		t.Error("expected close button for tab 0")
	}
	if tv.closeButtons[1] == nil {
		t.Error("expected close button for tab 1")
	}
}

func TestTabView_RemoveTabShrinksCloseButtonsInLockstep(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable = true
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	tv.AddTab("C", newTabPage("c"))
	cbA := tv.closeButtons[0]
	cbC := tv.closeButtons[2]

	tv.RemoveTab(1)

	if tv.Stack().Count() != 2 {
		t.Fatalf("expected 2 pages after remove, got %d", tv.Stack().Count())
	}
	if tv.closeButtons[0] != cbA {
		t.Errorf("closeButtons[0] should still be A's button")
	}
	if tv.closeButtons[1] != cbC {
		t.Errorf("closeButtons[1] should be C's button after middle removal")
	}
}

// TestTabView_ClosableXStaysWhileHoveringX is the regression guard for
// the "vanishing X" bug — moving the cursor onto the close button used
// to drop the label-button's hover state, which had been the only thing
// keeping the close-button painted. shouldPaintCloseAt now treats
// hovering either half as "show the X". The exercise runs on tab 1:
// tab 0 is active and shows its × unconditionally, so the hover rule
// can only be observed on an inactive tab.
func TestTabView_ClosableXStaysWhileHoveringX(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable = true
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))

	// Baseline: no hover anywhere, the close button is hidden.
	if tv.shouldPaintCloseAt(1) {
		t.Fatal("with no hover, close button should be hidden")
	}

	// Cursor over the label half (the Button) — close shows.
	lbl := tv.group.Button(1)
	lbl.SetHovered(true)
	if !tv.shouldPaintCloseAt(1) {
		t.Fatal("hovering the label should paint the close button")
	}

	// Cursor moves off the label and onto the close button itself —
	// the close button must STAY painted (this was the bug).
	lbl.SetHovered(false)
	tv.closeButtons[1].SetHovered(true)
	if !tv.shouldPaintCloseAt(1) {
		t.Fatal("hovering the close button itself should keep it painted; this is the regression")
	}

	// Cursor leaves both halves — close hides again.
	tv.closeButtons[1].SetHovered(false)
	if tv.shouldPaintCloseAt(1) {
		t.Fatal("with no half hovered, close button should hide")
	}
}

func TestTabView_ClosableClickFiresOnTabClose(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable = true
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))

	fired := -1
	tv.SubscribeTabClose(func(idx int) { fired = idx })

	// Simulate clicking tab 0's close button directly.
	tv.closeButtons[0].TriggerClick()

	if fired != 0 {
		t.Errorf("expected TabClose(0), got %d", fired)
	}
}

func TestTabView_ClosableClickAfterRemoveStillFindsCorrectIndex(t *testing.T) {
	tv := NewTabView("tv")
	tv.Closable = true
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	tv.AddTab("C", newTabPage("c"))

	fired := -1
	tv.SubscribeTabClose(func(idx int) { fired = idx })

	// Remove A (index 0); B is now at 0, C at 1.
	tv.RemoveTab(0)

	// The close button that was for C is now at closeButtons[1].
	// Clicking it should report index 1, not the original index 2.
	tv.closeButtons[1].TriggerClick()

	if fired != 1 {
		t.Errorf("expected TabClose(1) after removal of earlier tab, got %d", fired)
	}
}

// TestTabView_SetTabTooltipRoundTrip: SetTabTooltip stores the text and
// pushes it into the tab's attached ToolTip; TabTooltip reads it back.
func TestTabView_SetTabTooltipRoundTrip(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))

	tv.SetTabTooltip(0, "first")
	tv.SetTabTooltip(1, "second")

	if got := tv.TabTooltip(0); got != "first" {
		t.Errorf("TabTooltip(0)=%q, want %q", got, "first")
	}
	if tt := tv.tabTips[0]; tt == nil || tt.Text != "first" {
		t.Errorf("tabTips[0].Text mismatch (tt=%v)", tt)
	}
	if tt := tv.tabTips[1]; tt == nil || tt.Text != "second" {
		t.Errorf("tabTips[1].Text mismatch (tt=%v)", tt)
	}

	// Clearing back to "" makes the tooltip dormant (DrawOverlay suppresses
	// an empty-text tooltip).
	tv.SetTabTooltip(0, "")
	if tt := tv.tabTips[0]; tt == nil || tt.Text != "" {
		t.Errorf("after clear: tabTips[0].Text should be empty, tt=%v", tt)
	}
}

// TestTabView_RemoveTabShrinksTooltipsInLockstep verifies the tooltip
// bookkeeping stays index-aligned with the buttons under removal.
func TestTabView_RemoveTabShrinksTooltipsInLockstep(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	tv.AddTab("B", newTabPage("b"))
	tv.AddTab("C", newTabPage("c"))
	tv.SetTabTooltip(0, "a-hint")
	tv.SetTabTooltip(1, "b-hint")
	tv.SetTabTooltip(2, "c-hint")

	tv.RemoveTab(1) // drop B

	if len(tv.tabTips) != 2 || len(tv.tips) != 2 {
		t.Fatalf("after RemoveTab(1): tabTips=%d tips=%d, want 2 each",
			len(tv.tabTips), len(tv.tips))
	}
	if got := tv.TabTooltip(0); got != "a-hint" {
		t.Errorf("TabTooltip(0)=%q, want %q", got, "a-hint")
	}
	if got := tv.TabTooltip(1); got != "c-hint" {
		t.Errorf("TabTooltip(1)=%q, want %q (C moved up)", got, "c-hint")
	}
}

func TestTabView_SetTabTooltipOutOfRangeIsNoOp(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", newTabPage("a"))
	tv.SetTabTooltip(-1, "x")
	tv.SetTabTooltip(99, "y")
	if got := tv.TabTooltip(0); got != "" {
		t.Errorf("out-of-range writes should not leak into tab 0, got %q", got)
	}
}
