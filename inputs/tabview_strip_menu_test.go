package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTabViewStripMenu_HiddenWhenEmpty pins that the strip-end menu button
// is absent until SetStripMenu gives it items: with no call it is in
// neither Children() nor the reservation, with or without the "+".
func TestTabViewStripMenu_HiddenWhenEmpty(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))

	for _, c := range tv.Children() {
		if c == core.Widget(tv.StripMenuButton()) {
			t.Fatal("menu button must be absent from Children() with no SetStripMenu call")
		}
	}
	if got := tv.stripEndReserve(); got != 0 {
		t.Errorf("stripEndReserve() = %d, want 0 with neither button showing", got)
	}

	tv.ShowAddButton = true
	tv.SubscribeAddTab(func() {})
	for _, c := range tv.Children() {
		if c == core.Widget(tv.StripMenuButton()) {
			t.Fatal("menu button must be absent from Children() while it has no items")
		}
	}
	if got, want := tv.stripEndReserve(), addButtonWidth; got != want {
		t.Errorf("stripEndReserve() = %d, want %d (the '+' slot alone)", got, want)
	}
}

// TestTabViewStripMenu_ReservesOneSlot pins that one menu item buys one
// more addButtonWidth slot at the strip end, beside the "+" on the side
// nearer the tabs, overlapping neither the "+" nor any tab.
func TestTabViewStripMenu_ReservesOneSlot(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.ShowAddButton = true
	tv.SubscribeAddTab(func() {})
	base := tv.stripEndReserve()

	tv.SetStripMenu(theme.IconHistory, "Recent", []menus.MenuItem{{Label: "Doc 1"}})
	if got, want := tv.stripEndReserve(), base+addButtonWidth; got != want {
		t.Fatalf("stripEndReserve() = %d, want %d (one slot more)", got, want)
	}
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})

	found := false
	for _, c := range tv.Children() {
		if c == core.Widget(tv.StripMenuButton()) {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("menu button must be part of Children() while it has items")
	}
	mb := tv.StripMenuButton().Bounds()
	if mb.IsEmpty() {
		t.Fatal("menu button bounds must not be empty after Layout")
	}
	ab := tv.addButton.Bounds()
	if mb.Overlaps(ab) {
		t.Errorf("menu bounds %+v overlap '+' bounds %+v", mb, ab)
	}
	if mb.X+mb.W > ab.X {
		t.Errorf("menu button (right edge %d) must sit left of the '+' (left edge %d)", mb.X+mb.W, ab.X)
	}
	for i := 0; i < 2; i++ {
		if eb := tv.EntryBounds(i); mb.Overlaps(eb) {
			t.Errorf("menu bounds %+v overlap tab %d bounds %+v", mb, i, eb)
		}
	}
}

// TestTabViewStripMenu_ItemsReplace pins that a second SetStripMenu call
// replaces the items the button opens, and that an empty list hides the
// button again and frees its space.
func TestTabViewStripMenu_ItemsReplace(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	first := []menus.MenuItem{{Label: "Doc 1"}, {Label: "Doc 2"}}
	second := []menus.MenuItem{{Label: "Doc 3"}}

	tv.SetStripMenu(theme.IconHistory, "Recent", first)
	if got := tv.StripMenu(); len(got) != 2 || got[0].Label != "Doc 1" || got[1].Label != "Doc 2" {
		t.Fatalf("StripMenu() = %+v, want the first list", got)
	}

	tv.SetStripMenu(theme.IconHistory, "Recent", second)
	if got := tv.StripMenu(); len(got) != 1 || got[0].Label != "Doc 3" {
		t.Errorf("StripMenu() = %+v, want the second list", got)
	}
	if got := tv.StripMenuButton().Menu; len(got) != 1 || got[0].Label != "Doc 3" {
		t.Errorf("StripMenuButton().Menu = %+v, want the second list", got)
	}

	tv.SetStripMenu(theme.IconHistory, "Recent", nil)
	if got := tv.StripMenu(); len(got) != 0 {
		t.Errorf("StripMenu() = %+v, want empty after clearing", got)
	}
	for _, c := range tv.Children() {
		if c == core.Widget(tv.StripMenuButton()) {
			t.Error("menu button must leave Children() once its items are cleared")
		}
	}
	if got := tv.stripEndReserve(); got != 0 {
		t.Errorf("stripEndReserve() = %d, want 0 after clearing with no '+'", got)
	}
}

// TestTabViewStripMenu_VerticalRail pins the beside-the-"+" placement on a
// vertical rail: the menu button takes the slot above the "+", overlapping
// neither it nor any tab.
func TestTabViewStripMenu_VerticalRail(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.ShowAddButton = true
	tv.SubscribeAddTab(func() {})
	tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	tv.AddTab("Search", testutil.NewFakeLeaf("p1", 10, 10))
	tv.SetStripMenu(theme.IconHistory, "Recent", []menus.MenuItem{{Label: "Doc 1"}})
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	mb := tv.StripMenuButton().Bounds()
	if mb.IsEmpty() {
		t.Fatal("menu button bounds must not be empty after Layout")
	}
	ab := tv.addButton.Bounds()
	if mb.Overlaps(ab) {
		t.Errorf("menu bounds %+v overlap '+' bounds %+v", mb, ab)
	}
	if mb.Y+mb.H > ab.Y {
		t.Errorf("menu button (bottom edge %d) must sit above the '+' (top edge %d)", mb.Y+mb.H, ab.Y)
	}
	for i := 0; i < 2; i++ {
		if eb := tv.EntryBounds(i); mb.Overlaps(eb) {
			t.Errorf("menu bounds %+v overlap tab %d bounds %+v", mb, i, eb)
		}
	}
}
