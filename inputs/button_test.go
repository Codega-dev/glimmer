package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestNewButtonDefaultsToText pins the quiet default: a new Button is the
// Text variant, and its resolved resting style is the Text variant's.
func TestNewButtonDefaultsToText(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Cancel")
	if b.Variant != theme.ButtonText {
		t.Fatalf("NewButton Variant = %v, want ButtonText", b.Variant)
	}
	got := b.EffectiveStyle()
	if got == nil {
		t.Fatal("NewButton EffectiveStyle is nil")
	}
	want := buttonStylesForVariant(theme.Active().Tokens, theme.ButtonText).Normal
	if want == nil {
		t.Fatal("Text variant Normal style is nil")
	}
	if got.BackgroundColor == nil || want.BackgroundColor == nil || *got.BackgroundColor != *want.BackgroundColor {
		t.Errorf("resting background = %v, want Text variant's %v", got.BackgroundColor, want.BackgroundColor)
	}
	if got.TextColor == nil || want.TextColor == nil || *got.TextColor != *want.TextColor {
		t.Errorf("resting text colour = %v, want Text variant's %v", got.TextColor, want.TextColor)
	}
	filled := buttonStylesForVariant(theme.Active().Tokens, theme.ButtonFilled).Normal
	if filled != nil && filled.BackgroundColor != nil && got.BackgroundColor != nil && *got.BackgroundColor == *filled.BackgroundColor && *got.TextColor == *filled.TextColor {
		t.Error("new button resting style matches Filled, want Text")
	}
}

// TestButtonCatalogVariantDefaultsToText pins the catalog face of the same
// default: the Button Variant field's Default is ButtonText.
func TestButtonCatalogVariantDefaultsToText(t *testing.T) {
	w, ok := catalog.Get("Button")
	if !ok {
		t.Fatal("catalog has no Button entry")
	}
	for _, f := range w.Features {
		if f.Name == "Variant" {
			got, ok := f.Default.(theme.ButtonVariant)
			if !ok {
				t.Fatalf("Button Variant Default has type %T, want theme.ButtonVariant", f.Default)
			}
			if got != theme.ButtonText {
				t.Fatalf("Button catalog Variant Default = %v, want ButtonText", got)
			}
			return
		}
	}
	t.Fatal("Button catalog entry has no Variant feature")
}

// TestButtonStartIconMeasureStableBeforeLayout: a leading icon tightens the
// leading padding, and that padding must be in place when SetStartIcon
// returns — a Measure before the first layout that reports the icon-less
// padding makes the button shrink on the next pass (a layout that is not
// idempotent, caught by the scene sweep on the rule editor's Add bar).
func TestButtonStartIconMeasureStableBeforeLayout(t *testing.T) {
	installCardTheme(t)
	for _, size := range []theme.ButtonSize{theme.ButtonSizeSmall, theme.ButtonSizeMedium, theme.ButtonSizeLarge} {
		b := NewButton("b", "Add condition")
		b.SetVariant(theme.ButtonText)
		b.SetSize(size)
		b.SetStartIcon(theme.IconAdd)
		before := b.Measure(render.Constraints{})
		b.Layout(render.Rect{W: before.W, H: before.H})
		if after := b.Measure(render.Constraints{}); after != before {
			t.Errorf("size %v: Measure %v before the first layout, %v after", size, before, after)
		}
	}
}
