package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// dividerGroup builds a 4-button rail with a divider between the pairs.
func dividerGroup() *ButtonGroup {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.Gap = 1
	bg.CollapseToMenu = true
	bg.AddActionButton("a", "Alpha", func() {})
	bg.AddActionButton("b", "Beta", func() {})
	bg.AddDivider()
	bg.AddActionButton("c", "Gamma", func() {})
	bg.AddActionButton("d", "Delta", func() {})
	return bg
}

// TestButtonGroup_DividerIsFixedSlot pins the divider contract: a fixed
// positive width (not leftover-sharing), visible in Children, and painted
// by the bar — it never folds into the ⋮ menu and never appears in it.
func TestButtonGroup_DividerIsFixedSlot(t *testing.T) {
	bg := dividerGroup()
	if bg.kindAt(2) != kindDivider {
		t.Fatal("entry 2 must be a divider")
	}
	if bg.IsSpacer(2) {
		t.Error("a divider must not report as a spacer (spacers flex; dividers don't)")
	}
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})
	if !bg.IsOverflowing() {
		t.Fatal("expected overflow at half natural width")
	}
	// The divider stays laid out with a fixed positive slot.
	slot := bg.EntryBounds(2)
	if slot.W <= 0 {
		t.Errorf("divider slot width = %d, want a fixed positive slot", slot.W)
	}
	for _, m := range bg.overflowMenuItems() {
		if m.Label == "" {
			t.Error("folded menu rows must name their button")
		}
	}
	testutil.AssertBoundsContainment(t, bg)
}

// TestButtonGroup_DividerNeverFolds pins the fold set: only buttons fold,
// so squeezing to the minimum keeps every divider slot and folds buttons
// around them.
func TestButtonGroup_DividerNeverFolds(t *testing.T) {
	bg := dividerGroup()
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 4, H: nat.H})
	if got := bg.EntryBounds(2).W; got <= 0 {
		t.Errorf("divider slot collapsed to %d under a hard squeeze", got)
	}
	for i := range bg.buttons {
		if bg.kindAt(i) == kindDivider && bg.overflowHidden[i] {
			t.Errorf("divider entry %d folded — chrome has no menu representation", i)
		}
	}
}

// TestButtonGroup_PinnedHeadNeverFolds pins the fixed head: the leading
// PinnedCount entries survive any squeeze while the tail folds first.
func TestButtonGroup_PinnedHeadNeverFolds(t *testing.T) {
	bg := dividerGroup()
	bg.SetPinnedCount(2)
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 4, H: nat.H})
	for _, idx := range []int{0, 1} {
		if bg.overflowHidden[idx] {
			t.Errorf("pinned entry %d folded under a squeeze", idx)
		}
	}
	if !bg.IsOverflowing() {
		t.Error("expected the unpinned tail to overflow")
	}
	// Negative clamps to zero (everything foldable).
	bg.SetPinnedCount(-3)
	if bg.PinnedCount != 0 {
		t.Errorf("PinnedCount = %d after negative set, want 0", bg.PinnedCount)
	}
}

// TestButtonGroup_NoFrameByDefault pins the opt-in: a plain rail paints
// no bar frame (the historical transparent rail), while a set Elevation
// raises tone + shadow through the Container pattern.
func TestButtonGroup_NoFrameByDefault(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	if bg.wantsFrame() {
		t.Error("a zero-value rail must not paint a frame")
	}
	if bg.resolvedElevation() != 0 {
		t.Errorf("resolved elevation = %d, want flat 0", bg.resolvedElevation())
	}
	bg.Elevation = theme.DimValue{Literal: 2}
	if !bg.wantsFrame() {
		t.Error("a set Elevation must opt the rail into its bar frame")
	}
	if bg.resolvedElevation() != 2 {
		t.Errorf("resolved elevation = %d, want 2", bg.resolvedElevation())
	}
	tok := theme.Active().Tokens
	if bg.frameFill(0) != tok.SurfaceAtElevation(0) {
		t.Error("flat frame fill must read the ladder base tone")
	}
	if bg.frameFill(2) != tok.SurfaceAtElevation(2) {
		t.Error("raised frame fill must read the ladder tone for its level")
	}
}

// TestButtonGroup_ResetDropsEverything pins wholesale rebuilds: after
// Reset the rail holds no entries, no selection, no fold, and stays
// usable for repopulation.
func TestButtonGroup_ResetDropsEverything(t *testing.T) {
	bg := dividerGroup()
	bg.Select(0)
	bg.Reset()
	if bg.Len() != 0 {
		t.Errorf("Len after Reset = %d, want 0", bg.Len())
	}
	if bg.Active() != -1 {
		t.Errorf("Active after Reset = %d, want -1", bg.Active())
	}
	if bg.IsOverflowing() {
		t.Error("a reset rail must not report overflow")
	}
	bg.AddActionButton("n", "New", func() {})
	if bg.Len() != 1 {
		t.Errorf("Len after repopulate = %d, want 1", bg.Len())
	}
}

// TestButtonGroup_ToolbarFloatingVariant pins the floating face: applying
// it raises the rail into its bar frame (tonal fill + shadow) with the
// tail folding into ⋮ when narrow.
func TestButtonGroup_ToolbarFloatingVariant(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonText)
	bg.AddActionButton("a", "Alpha", func() {})
	bg.AddActionButton("b", "Beta", func() {})
	if bg.wantsFrame() {
		t.Fatal("a plain rail must not paint a frame")
	}
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "ToolbarFloating"); err != nil {
		t.Fatalf("ApplyVariant ToolbarFloating: %v", err)
	}
	if !bg.wantsFrame() {
		t.Error("ToolbarFloating must opt the rail into its bar frame")
	}
	if bg.resolvedElevation() != 2 {
		t.Errorf("resolved elevation = %d, want 2", bg.resolvedElevation())
	}
	if !bg.CollapseToMenu {
		t.Error("ToolbarFloating must pin CollapseToMenu (a floating bar folds, never overpaints)")
	}
}
