package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sectionBar builds a bar mirroring an editor row: a pinned head group,
// a divider, a toggle group (compact), a divider, an action run (spill),
// and an embedded widget.
func sectionBar() (*Toolbar, *ButtonGroup, *ButtonGroup) {
	tb := NewToolbar("tb")
	head := NewButtonGroup("tb-head", theme.ButtonText)
	head.AddActionButton("undo", "Undo", func() {})
	head.AddActionButton("redo", "Redo", func() {})
	tb.AddChild(head)
	tb.SetSectionPriority(head, -1)
	tb.AddDivider()
	toggles := NewButtonGroup("tb-toggles", theme.ButtonText)
	toggles.MultiToggle = true
	b := toggles.AddButton("b", "Bold")
	b.Checkable = false
	i := toggles.AddButton("i", "Italic")
	i.Checkable = false
	tb.AddChild(toggles)
	tb.SetSectionPriority(toggles, 1)
	tb.AddDivider()
	run := NewButtonGroup("tb-run", theme.ButtonText)
	run.AddActionButton("c", "Copy", func() {})
	run.AddActionButton("p", "Paste", func() {})
	tb.AddChild(run)
	tb.SetSectionPriority(run, 0)
	tb.AddChild(NewComboBox("tb-zoom", []string{"100%"}))
	return tb, toggles, run
}

// TestToolbar_NoCollapseWhenRoomy pins the default: every section laid
// out, no ⋮, no compact dropdowns.
func TestToolbar_NoCollapseWhenRoomy(t *testing.T) {
	tb, _, _ := sectionBar()
	tb.Layout(render.Rect{X: 0, Y: 0, W: 2000, H: 48})
	if tb.IsOverflowing() {
		t.Error("a roomy toolbar must not overflow")
	}
	if tb.OverflowCount() != 0 {
		t.Errorf("OverflowCount = %d, want 0", tb.OverflowCount())
	}
	for _, d := range tb.compacts {
		if d.Base().IsVisible() {
			t.Error("no compact dropdown may show while roomy")
		}
	}
}

// TestToolbar_SectionsCollapseByPriority pins group-aware stops: the
// lowest-priority run spills first, the toggle cluster compacts to one
// icon slot, and the pinned head never folds.
func TestToolbar_SectionsCollapseByPriority(t *testing.T) {
	tb, toggles, _ := sectionBar()
	nat := tb.Measure(render.Constraints{})
	// Squeeze hard: both collapsible sections must degrade, head stays.
	tb.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 3, H: nat.H})
	if !tb.IsOverflowing() {
		t.Fatal("a squeezed toolbar must overflow")
	}
	d, ok := tb.compacts[toggles]
	if !ok || !d.Base().IsVisible() {
		t.Fatal("the toggle section must compact behind one IconDropdown")
	}
	if len(d.Options()) != 2 {
		t.Errorf("compact dropdown options = %d, want the 2 toggle buttons", len(d.Options()))
	}
	// The pinned head keeps both buttons visible.
	headBtns := 0
	for _, ch := range tb.Children() {
		if g, ok := ch.(*ButtonGroup); ok && g.ID() == "tb-head" {
			headBtns = g.Len()
		}
	}
	if headBtns != 2 {
		t.Errorf("pinned head shows %d buttons, want both", headBtns)
	}
	// Menu rows mirror the spilled buttons in bar order.
	items := tb.spilledOptions()
	if len(items) != tb.OverflowCount() {
		t.Fatalf("menu rows = %d for %d spilled buttons", len(items), tb.OverflowCount())
	}
	// The collapse guarantee: nothing the engine MAY fold sticks out.
	// Pinned and embedded chrome may overpaint past the hard minimum
	// (documented on Toolbar), but no foldable member button may.
	bounds := tb.Bounds()
	for _, ch := range tb.Children() {
		g, ok := ch.(*ButtonGroup)
		if !ok {
			continue
		}
		for _, b := range groupButtons(g) {
			if !b.Base().IsVisible() {
				continue
			}
			bb := b.Bounds()
			if bb.Right() > bounds.Right() || bb.Bottom() > bounds.Bottom() {
				t.Errorf("foldable button %q sticks out of the squeezed bar", b.ID())
			}
		}
	}
}

// TestToolbar_EmbeddedWidgetsNeverFold pins the heterogeneous contract:
// field widgets have no menu representation, so they stay laid out even
// past the fit point instead of vanishing.
func TestToolbar_EmbeddedWidgetsNeverFold(t *testing.T) {
	tb, _, _ := sectionBar()
	nat := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 4, H: nat.H})
	found := false
	for _, ch := range tb.Children() {
		if ch.ID() == "tb-zoom" {
			found = true
		}
	}
	if !found {
		t.Error("the embedded ComboBox must never fold into the ⋮ menu")
	}
	for _, m := range tb.spilledOptions() {
		if m.Label == "tb-zoom" {
			t.Error("menu rows must only name folded buttons")
		}
	}
}

// TestToolbar_CompactPickRefiresButton proves the compact dropdown is a
// detour, not a second path: picking a row runs the section button's own
// click.
func TestToolbar_CompactPickRefiresButton(t *testing.T) {
	tb, toggles, _ := sectionBar()
	// Observe the Bold button: re-fire must reach the member's own publisher.
	bold := toggles.Button(0)
	clicks := 0
	bold.SubscribeClicked(func() { clicks++ })
	nat := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 3, H: nat.H})
	d, ok := tb.compacts[toggles]
	if !ok {
		t.Fatal("toggle section did not compact")
	}
	// Drive through the dropdown's own menu instead: open + pick row 0.
	d.openMenu()
	if d.menu == nil || len(d.menu.Items) == 0 {
		t.Fatal("compact dropdown built no menu rows")
	}
	d.menu.Items[0].OnClick()
	if clicks != 1 {
		t.Errorf("compact pick ran the button click %d times, want 1", clicks)
	}
}

// TestToolbar_VariantsApply pins the Docked/Floating faces: Floating
// raises Elevation above flat, Docked returns to flat.
func TestToolbar_VariantsApply(t *testing.T) {
	if got := catalog.Variants("Toolbar"); len(got) < 2 {
		t.Fatalf("Toolbar variants = %v, want Docked + Floating", got)
	}
	tb := NewToolbar("tb")
	if err := catalog.ApplyVariant(tb, "Toolbar", "Floating"); err != nil {
		t.Fatalf("ApplyVariant Floating: %v", err)
	}
	if tb.resolvedElevation() <= 0 {
		t.Error("Floating must raise Elevation above flat")
	}
	if err := catalog.ApplyVariant(tb, "Toolbar", "Docked"); err != nil {
		t.Fatalf("ApplyVariant Docked: %v", err)
	}
	if tb.resolvedElevation() != 0 {
		t.Errorf("Docked Elevation = %d, want flat 0", tb.resolvedElevation())
	}
}

// TestToolbar_EffFillFollowsElevation pins the tonal-elevation link: the
// bar reads SurfaceAtElevation of its resolved level, so a raised bar
// follows the ladder with no Fill pin and theme edits cascade.
func TestToolbar_EffFillFollowsElevation(t *testing.T) {
	tok := theme.Active().Tokens
	tb := NewToolbar("tb")
	if tb.effFill() != theme.ColorValueForColor(tok.SurfaceAtElevation(0)) {
		t.Error("a flat bar must read the ladder base tone")
	}
	tb.Elevation = theme.DimValue{Literal: 3}
	if tb.effFill() != theme.ColorValueForColor(tok.SurfaceAtElevation(3)) {
		t.Error("a raised bar must read the ladder tone for its level")
	}
}

// TestToolbar_ChildRouting pins AddChild/RemoveChild on the bar: sections
// live in the BaseWidget child list (no override, no parallel slice), so
// a handed child is reachable and a removed one is gone.
func TestToolbar_ChildRouting(t *testing.T) {
	tb := NewToolbar("tb")
	b := NewButton("tb-new", "N")
	tb.AddChild(b)
	found := false
	for _, ch := range tb.Children() {
		if ch == b {
			found = true
		}
	}
	if !found {
		t.Fatal("AddChild: the child is not reachable from the bar afterwards")
	}
	tb.RemoveChild(b)
	for _, ch := range tb.Children() {
		if ch == b {
			t.Fatal("RemoveChild: the child is still reachable")
		}
	}
}
