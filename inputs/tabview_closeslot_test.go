package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// closableStrip lays out a three-tab closable strip (tab 0 active, as
// AddTab selects the first) at 720x480 — the fixture for the close-slot
// rules: labels centre at rest, the slot is reserved only where it shows,
// and no tab edge moves.
func closableStrip(t *testing.T) *TabView {
	t.Helper()
	tv := NewTabView("tv")
	tv.Closable = true
	for _, label := range []string{"File 1", "File 2", "File 3"} {
		tv.AddTab(label, newTabPage(label))
	}
	tv.Layout(render.Rect{W: 720, H: 480})
	if tv.Active() != 0 {
		t.Fatalf("setup: active tab = %d, want 0", tv.Active())
	}
	return tv
}

// slotEnd is the right edge of tab i's close slot: the close button's right
// edge plus the pad that insets it from the tab's end.
func slotEnd(tv *TabView, i int) int {
	return tv.closeButtons[i].Bounds().X + closeButtonSize() + closeSlotPad()
}

// TestClosableRestTabLabelSpansSlot pins the at-rest rule: an inactive tab
// with no badge shows no close affordance, so its label button spans the
// whole tab and its text centres on the tab. The active tab keeps its ×
// visible, so its label ends before the slot as always.
func TestClosableRestTabLabelSpansSlot(t *testing.T) {
	tv := closableStrip(t)
	for i := 1; i < 3; i++ {
		if got, want := tv.HeaderButton(i).Bounds().Right(), slotEnd(tv, i); got != want {
			t.Errorf("tab %d at rest: label right = %d, want the slot end %d", i, got, want)
		}
	}
	want := tv.closeButtons[0].Bounds().X - closeSlotPad()
	if got := tv.HeaderButton(0).Bounds().Right(); got != want {
		t.Errorf("active tab: label right = %d, want %d (ends before the close slot)", got, want)
	}
}

// TestClosableHoverKeepsTabEdges pins that hovering moves no edge: only the
// hovered label shrinks, by exactly the reserved close width. Tab left
// edges, close-button bounds and slot ends must be identical before and
// after, so the pointer never finds the tab under it changed while it sits
// still.
func TestClosableHoverKeepsTabEdges(t *testing.T) {
	tv := closableStrip(t)
	labelXs := make([]int, 3)
	cbBounds := make([]render.Rect, 3)
	ends := make([]int, 3)
	for i := 0; i < 3; i++ {
		labelXs[i] = tv.HeaderButton(i).Bounds().X
		cbBounds[i] = tv.closeButtons[i].Bounds()
		ends[i] = slotEnd(tv, i)
	}
	wBefore := tv.HeaderButton(1).Bounds().W

	tv.HeaderButton(1).SetHovered(true)
	tv.Layout(render.Rect{W: 720, H: 480})

	for i := 0; i < 3; i++ {
		if got := tv.HeaderButton(i).Bounds().X; got != labelXs[i] {
			t.Errorf("tab %d label X moved on hover: %d, want %d", i, got, labelXs[i])
		}
		if got := tv.closeButtons[i].Bounds(); got != cbBounds[i] {
			t.Errorf("tab %d close bounds moved on hover: %+v, want %+v", i, got, cbBounds[i])
		}
		if got := slotEnd(tv, i); got != ends[i] {
			t.Errorf("tab %d slot end moved on hover: %d, want %d", i, got, ends[i])
		}
	}
	if got, want := wBefore-tv.HeaderButton(1).Bounds().W, tv.closeWidthAt(1); got != want {
		t.Errorf("hovered label shrank by %d, want closeWidthAt(1) = %d", got, want)
	}
}

// TestClosableActiveTabShowsClose pins that the active tab's × is always
// painted — its reserved slot is never empty — while inactive tabs at rest
// hide theirs.
func TestClosableActiveTabShowsClose(t *testing.T) {
	tv := closableStrip(t)
	if !tv.shouldPaintCloseAt(0) {
		t.Error("active tab must paint its close × at rest")
	}
	for i := 1; i < 3; i++ {
		if tv.shouldPaintCloseAt(i) {
			t.Errorf("inactive tab %d must hide its close × at rest", i)
		}
	}
}

// TestClosableRestTabWithBadgeKeepsSlot pins the badge rule: a badge shown
// in the close slot claims it, so even an inactive tab at rest ends its
// label before the slot.
func TestClosableRestTabWithBadgeKeepsSlot(t *testing.T) {
	tv := closableStrip(t)
	tv.SetTabBadge(2, NewBadge("dot"))
	tv.Layout(render.Rect{W: 720, H: 480})
	if got := tv.HeaderButton(2).Bounds().Right(); got >= slotEnd(tv, 2) {
		t.Errorf("badged tab: label right = %d, want it to end before the slot end %d", got, slotEnd(tv, 2))
	}
}
