package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonCloseVariant_DismissAffordance pins the dense dismiss variant:
// transparent at rest, a state-layer wash (never an invisible luminance shift
// on transparency) on hover/pressed, and the tab-close 12dp glyph in a 16dp
// target regardless of Size.
func TestButtonCloseVariant_DismissAffordance(t *testing.T) {
	tok := muiLikeTokens()
	bs := buttonStylesForVariant(tok, theme.ButtonClose)

	if bs.Normal == nil || bs.Hover == nil || bs.Pressed == nil {
		t.Fatal("ButtonClose variant is unpopulated (Normal/Hover/Pressed nil)")
	}
	if bs.Normal.BackgroundColor == nil || bs.Normal.BackgroundColor.A != 0 {
		t.Errorf("ButtonClose rest background = %+v, want transparent", bs.Normal.BackgroundColor)
	}
	wantHover := render.WithOpacity(tok.OnSurfaceVariant, render.StateHoverOpacity)
	if bs.Hover.BackgroundColor == nil || *bs.Hover.BackgroundColor != wantHover {
		t.Errorf("ButtonClose hover background = %+v, want state-layer wash %+v", bs.Hover.BackgroundColor, wantHover)
	}
	wantPressed := render.WithOpacity(tok.OnSurfaceVariant, render.StatePressedOpacity)
	if bs.Pressed.BackgroundColor == nil || *bs.Pressed.BackgroundColor != wantPressed {
		t.Errorf("ButtonClose pressed background = %+v, want state-layer wash %+v", bs.Pressed.BackgroundColor, wantPressed)
	}
	if bs.Normal.TextColor == nil || *bs.Normal.TextColor != tok.OnSurfaceVariant {
		t.Errorf("ButtonClose rest glyph = %+v, want OnSurfaceVariant %+v", bs.Normal.TextColor, tok.OnSurfaceVariant)
	}
	if bs.Checked == nil || bs.CheckedHover == nil || bs.CheckedPressed == nil {
		t.Error("ButtonClose must define the Checked trio like the Icon variant")
	}
}

// TestButtonCloseVariant_GeometryIsVariantOwned verifies the Close geometry is
// pinned by the variant: the 12dp glyph / 16dp target holds across densities,
// while an explicit SetIconSize still overrides the glyph.
func TestButtonCloseVariant_GeometryIsVariantOwned(t *testing.T) {
	for _, size := range []theme.ButtonSize{theme.ButtonSizeSmall, theme.ButtonSizeMedium, theme.ButtonSizeLarge} {
		b := NewButton("close", "")
		b.SetVariant(theme.ButtonClose)
		b.SetSize(size)
		if !b.isIconVariant() {
			t.Errorf("Size %v: Close must belong to the icon-button family", size)
		}
		glyph, pad := b.iconVariantMetrics()
		if glyph != closeIconSize() {
			t.Errorf("Size %v: glyph = %d, want tab-close %d", size, glyph, closeIconSize())
		}
		if side := glyph + 2*pad; side != closeButtonSize() {
			t.Errorf("Size %v: target = %d, want %d", size, side, closeButtonSize())
		}
		if sz := b.Measure(render.Constraints{}); sz.W != closeButtonSize() || sz.H != closeButtonSize() {
			t.Errorf("Size %v: natural size = %+v, want %dx%d", size, sz, closeButtonSize(), closeButtonSize())
		}
	}

	b := NewButton("close-big", "")
	b.SetVariant(theme.ButtonClose)
	b.SetIconSize(20)
	if glyph, _ := b.iconVariantMetrics(); glyph != 20 {
		t.Errorf("explicit IconSize: glyph = %d, want 20", glyph)
	}
}

// TestButtonCloseVariant_HoverReadsAtRuntime guards the original bug report —
// hovering the binder's ✕ showed no difference — at the widget level: the
// resolved hover background must be a visible wash over rest.
func TestButtonCloseVariant_HoverReadsAtRuntime(t *testing.T) {
	setTestTheme(t)
	b := NewButton("close", "")
	b.SetVariant(theme.ButtonClose)
	b.SetStartIcon(theme.IconClose)

	if b.rNormal == nil || b.rHover == nil {
		t.Fatal("Close button has no resolved rest/hover style")
	}
	rest, hover := b.rNormal.BackgroundColor, b.rHover.BackgroundColor
	if rest != nil && hover != nil && *rest == *hover {
		t.Error("Close hover background == rest background — hover shows no difference")
	}
	if hover == nil || hover.A == 0 {
		t.Error("Close hover wash is fully transparent — hover shows no difference")
	}
}
