package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestChip_SmallShrinks asserts ChipSizeSmall produces a shorter pill than
// the Medium default.
func TestChip_SmallShrinks(t *testing.T) {
	installSelectionTheme(t)
	med := NewChip("c", "Hello")
	medSz := med.Measure(render.Constraints{})
	small := NewChip("c", "Hello")
	small.ChipSize = ChipSizeSmall
	smSz := small.Measure(render.Constraints{})
	if smSz.H >= medSz.H {
		t.Errorf("Small Chip should shrink height: med=%d small=%d", medSz.H, smSz.H)
	}
}

// TestChip_IconAndDeleteWidenChip asserts Icon and Deletable each grow the
// measured width — they reserve their slot regardless of value.
func TestChip_IconAndDeleteWidenChip(t *testing.T) {
	installSelectionTheme(t)
	plain := NewChip("c", "Hello").Measure(render.Constraints{}).W

	withIcon := NewChip("c", "Hello")
	withIcon.Icon = "home"
	if got := withIcon.Measure(render.Constraints{}).W; got <= plain {
		t.Errorf("Icon should widen chip: plain=%d withIcon=%d", plain, got)
	}

	deletable := NewChip("c", "Hello")
	deletable.Deletable = true
	if got := deletable.Measure(render.Constraints{}).W; got <= plain {
		t.Errorf("Deletable should widen chip: plain=%d deletable=%d", plain, got)
	}
}

// TestChip_ClickableFiresClicked asserts a click outside the delete
// region fires Clicked when Clickable is true. Chip now routes through
// Button's click machinery so the event is fired on OnClick (mouse-up
// inside bounds), matching MUI semantics.
func TestChip_ClickableFiresClicked(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "Hi")
	c.Clickable = true
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 32})

	count := 0
	c.SubscribeClicked(func() { count++ })

	c.Base().OnClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: 16},
	})
	if count != 1 {
		t.Errorf("Clicked fired %d times; want 1", count)
	}
}

// TestChip_DeleteRegionFiresDeletedNotClicked asserts a click inside the
// delete X region fires Deleted and does NOT fire Clicked even when both
// Clickable and Deletable are true.
func TestChip_DeleteRegionFiresDeletedNotClicked(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "Hi")
	c.Clickable = true
	c.Deletable = true
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 32})

	clicked, deleted := 0, 0
	c.SubscribeClicked(func() { clicked++ })
	c.SubscribeDeleted(func() { deleted++ })

	// Click the centre of the trailing delete region.
	dr := c.deleteRect()
	c.Base().OnClick(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: dr.X + dr.W/2, Y: dr.Y + dr.H/2},
	})
	if deleted != 1 || clicked != 0 {
		t.Errorf("delete-region click: deleted=%d clicked=%d; want 1 / 0", deleted, clicked)
	}
}

// TestChip_CheckedDrawsNoOutline pins the single-active-signal rule for Chip:
// a checked chip carries its selected fill only. The outlined variant keeps
// its 1dp resting outline while unchecked, but once checked the outline must
// go (BorderWidth 0) while the fill stays.
func TestChip_CheckedDrawsNoOutline(t *testing.T) {
	installSelectionTheme(t)
	for _, variant := range []ChipVariant{ChipFilled, ChipOutlined} {
		c := NewChip("c", "Hi")
		c.SetChipVariant(variant)
		c.Checkable = true
		c.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})

		if variant == ChipOutlined {
			if got := c.Button.EffectiveStyle().BorderWidth; got != 1 {
				t.Errorf("outlined unchecked chip should keep its resting outline, BorderWidth=%d", got)
			}
		}

		c.SetChecked(true)
		c.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})

		cs := c.Button.CheckedStyle
		if cs == nil {
			t.Fatalf("variant %d: checked chip must define its own checked style (fill-only), got nil", variant)
		}
		if cs.BorderWidth != 0 {
			t.Errorf("variant %d: checked chip must draw no outline, CheckedStyle.BorderWidth=%d", variant, cs.BorderWidth)
		}
		if cs.BackgroundColor == nil || cs.BackgroundColor.A == 0 {
			t.Errorf("variant %d: checked chip must keep its fill (no outline does not mean no fill)", variant)
		}
		if got := c.Button.EffectiveStyle().BorderWidth; got != 0 {
			t.Errorf("variant %d: checked chip paints BorderWidth=%d, want 0", variant, got)
		}
	}
}

// TestChip_DisabledBlocksAllInput asserts Enabled=false suppresses both Clicked
// and Deleted regardless of region.
func TestChip_DisabledBlocksAllInput(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "Hi")
	c.Clickable = true
	c.Deletable = true
	c.SetEnabled(false)
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 32})

	clicked, deleted := 0, 0
	c.SubscribeClicked(func() { clicked++ })
	c.SubscribeDeleted(func() { deleted++ })

	c.Base().OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 16}})
	c.Base().OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 90, Y: 16}})
	if clicked != 0 || deleted != 0 {
		t.Errorf("disabled chip fired: clicked=%d deleted=%d; want 0 / 0", clicked, deleted)
	}
}

// TestChipDefaultFloorsMinAtNatural asserts a plain NewChip still floors
// Hints.Min.W at its natural width, so the default behaviour is unchanged.
func TestChipDefaultFloorsMinAtNatural(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "a very long label that should floor the min width")
	sz := c.Measure(render.Constraints{})
	if c.Base().Hints.Min.W != sz.W {
		t.Errorf("Min.W = %d, want natural %d", c.Base().Hints.Min.W, sz.W)
	}
}

// TestChipShrinkToFit asserts the shrink-to-fit mode tracks Max.W to the
// natural content width across a relabel and floors Max.W at Min.W.
func TestChipShrinkToFit(t *testing.T) {
	installSelectionTheme(t)
	c := NewChip("c", "short")
	c.shrinkToFit = true
	c.Measure(render.Constraints{})
	shortCap := c.Base().Hints.Max.W

	long := strings.Repeat("x", 40)
	c.Label.Text = long
	c.Measure(render.Constraints{})
	longCap := c.Base().Hints.Max.W
	if longCap <= shortCap {
		t.Fatalf("Max.W did not grow on relabel: short=%d long=%d", shortCap, longCap)
	}
	plain := NewChip("p", long)
	natural := plain.Measure(render.Constraints{}).W
	if longCap < natural {
		t.Errorf("Max.W = %d, want at least natural %d", longCap, natural)
	}

	c2 := NewChip("c2", "a")
	c2.shrinkToFit = true
	c2.Measure(render.Constraints{})
	if c2.Base().Hints.Max.W < c2.Base().Hints.Min.W {
		t.Errorf("Max.W %d < Min.W %d", c2.Base().Hints.Max.W, c2.Base().Hints.Min.W)
	}
}
