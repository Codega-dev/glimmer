package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A widget that resolves its own chrome from its own state must not do it
// through SetStyle: that is the owner's channel, and overwriting it discards
// styling the owner asked for. Button used to, so the designer's Style section
// (and a generated Build()'s SetStyle line) had no visible effect — the next
// Layout re-installed the variant chrome one line later, silently. The fix is
// the derived-style channel on core.BaseWidget; these tests hold that line for
// the whole Button family, which is every widget that derives its own chrome.

// fillColor returns the colour painted in r's left gutter at half height: past
// the border, inside the horizontal padding, and so clear of the label glyphs —
// sampling the geometric centre instead lands on the text at some densities and
// reads back an antialiased glyph edge rather than the fill.
func fillColor(t *testing.T, w core.Widget, r render.Rect) color.RGBA {
	t.Helper()
	s := canvas.NewCPUSurface(r.X+r.W+8, r.Y+r.H+8)
	w.Layout(r)
	w.Draw(s)
	return s.Image().RGBAAt(r.X+8, r.Y+r.H/2)
}

func TestButton_OwnerStyleSurvivesStateAndLayout(t *testing.T) {
	applyDefaultTheme(t)
	pinned := color.RGBA{R: 0x1c, G: 0x9b, B: 0x4f, A: 0xff}

	b := NewButton("b", "Click")
	b.SetVariant(theme.ButtonFilled)
	b.SetStyle(&render.Style{BackgroundColor: &pinned})

	bounds := render.Rect{X: 4, Y: 4, W: 120, H: 40}
	if got := fillColor(t, b, bounds); got != pinned {
		t.Fatalf("owner background not painted: got %v, want %v", got, pinned)
	}

	// Every one of these re-derives the button's chrome. None may discard the
	// owner's fill; the derived style is what they replace.
	for _, step := range []struct {
		name string
		do   func()
	}{
		{"a second layout pass", func() { b.Layout(bounds) }},
		{"hover", func() { b.SetHovered(true) }},
		{"press", func() { b.hovered, b.pressed = false, true; b.applyVisualState() }},
		{"release", func() { b.pressed = false; b.applyVisualState() }},
		{"variant change", func() { b.SetVariant(theme.ButtonOutlined) }},
		{"density change", func() { b.SetSize(theme.ButtonSizeLarge) }},
		{"disable", func() { b.Enabled = false; b.applyVisualState() }},
	} {
		step.do()
		if got := fillColor(t, b, bounds); got != pinned {
			t.Errorf("%s discarded the owner's background: got %v, want %v", step.name, got, pinned)
		}
		if st := b.Style(); st == nil || st.BackgroundColor == nil || *st.BackgroundColor != pinned {
			t.Errorf("%s clobbered Style(): got %+v", step.name, st)
		}
	}
}

// The owner pins one slot; every slot it left alone still comes from the
// variant. A style override is an overlay, not a replacement — otherwise
// setting a background would strip the button's text colour and padding.
func TestButton_OwnerStyleOverlaysRatherThanReplaces(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Click")
	b.SetVariant(theme.ButtonFilled)
	variant := b.EffectiveStyle()
	if variant == nil || variant.TextColor == nil || variant.Padding == (render.Box{}) {
		t.Fatalf("variant chrome missing a text colour or padding to preserve: %+v", variant)
	}
	wantText, wantPad := *variant.TextColor, variant.Padding

	pinned := color.RGBA{R: 0x1c, G: 0x9b, B: 0x4f, A: 0xff}
	b.SetStyle(&render.Style{BackgroundColor: &pinned})
	b.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})

	eff := b.EffectiveStyle()
	if eff.BackgroundColor == nil || *eff.BackgroundColor != pinned {
		t.Errorf("background: got %v, want the owner's %v", eff.BackgroundColor, pinned)
	}
	if eff.TextColor == nil || *eff.TextColor != wantText {
		t.Errorf("text colour: got %v, want the variant's %v", eff.TextColor, wantText)
	}
	if eff.Padding != wantPad {
		t.Errorf("padding: got %+v, want the variant's %+v", eff.Padding, wantPad)
	}
}

// Nothing above may cost the un-styled case anything: a button the owner never
// touched must still paint exactly its variant chrome, and must still hand back
// a stable style pointer across layouts (Repaint bubbles to the root, so a fresh
// pointer per frame dirties the whole tree — see sizedStyle).
func TestButton_UnstyledStillFollowsVariant(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Click")
	b.SetVariant(theme.ButtonFilled)
	bounds := render.Rect{X: 0, Y: 0, W: 120, H: 40}
	b.Layout(bounds)

	want := buttonStylesForVariant(theme.Active().Tokens, theme.ButtonFilled).Normal
	eff := b.EffectiveStyle()
	if eff == nil || eff.BackgroundColor == nil || want.BackgroundColor == nil ||
		*eff.BackgroundColor != *want.BackgroundColor {
		t.Errorf("unstyled background = %v, want the variant's %v", eff.BackgroundColor, want.BackgroundColor)
	}
	if b.Style() != nil {
		t.Errorf("an unstyled button must report no owner style, got %+v", b.Style())
	}
	first := b.EffectiveStyle()
	b.Layout(bounds)
	if b.EffectiveStyle() != first {
		t.Error("a settled button handed back a fresh style pointer on re-layout (repaint churn)")
	}
}

// The same contract on the widgets built out of Button, driven the way a page
// would: each re-derives its chrome on hover, and none may take the owner's
// fill with it.
func TestButtonFamily_OwnerStyleSurvivesHover(t *testing.T) {
	applyDefaultTheme(t)
	pinned := color.RGBA{R: 0x1c, G: 0x9b, B: 0x4f, A: 0xff}

	iconButton := NewButton("ib", "")
	iconButton.SetVariant(theme.ButtonIcon)
	iconButton.SetIconName("add")

	for _, tc := range []struct {
		name string
		w    interface {
			core.Widget
			SetHovered(bool)
		}
		bounds render.Rect
	}{
		{"icon-variant Button", iconButton, render.Rect{X: 4, Y: 4, W: 56, H: 56}},
		{"FAB", NewFAB("fab", "add"), render.Rect{X: 4, Y: 4, W: 56, H: 56}},
		{"Chip", NewChip("chip", "Tag"), render.Rect{X: 4, Y: 4, W: 96, H: 32}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.w.SetStyle(&render.Style{BackgroundColor: &pinned})
			if got := fillColor(t, tc.w, tc.bounds); got != pinned {
				t.Fatalf("owner background not painted: got %v, want %v", got, pinned)
			}
			tc.w.SetHovered(true)
			if got := fillColor(t, tc.w, tc.bounds); got != pinned {
				t.Errorf("hover discarded the owner's background: got %v, want %v", got, pinned)
			}
		})
	}
}

// A focused tab-strip button must paint exactly what an unfocused one paints:
// the active-tab underline is already the selection chrome, and the M3 focus
// ring around the tab read as a second, competing indicator — it lingered
// after every mouse click, since clicking a tab focuses it. The Filled control
// below proves the harness can see a ring when one is painted, so an identical
// Tab pair means suppression, not a blind test.
func TestButtonTab_FocusRingSuppressed(t *testing.T) {
	applyDefaultTheme(t)
	bounds := render.Rect{X: 10, Y: 10, W: 120, H: 32}
	shot := func(variant theme.ButtonVariant, focused bool) []byte {
		t.Helper()
		b := NewButton("focus-ring", "Tab one")
		b.SetVariant(variant)
		b.Layout(bounds)
		b.focused = focused
		s := canvas.NewCPUSurface(bounds.X+bounds.W+16, bounds.Y+bounds.H+16)
		bg := theme.Active().Tokens.SurfaceDim
		s.FillRect(image.Rect(0, 0, bounds.X+bounds.W+16, bounds.Y+bounds.H+16), bg)
		b.Draw(s)
		out := make([]byte, len(s.Image().Pix))
		copy(out, s.Image().Pix)
		return out
	}
	same := func(a, b []byte) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	if got, want := shot(theme.ButtonTab, true), shot(theme.ButtonTab, false); !same(got, want) {
		t.Error("focused Tab button paints differently from unfocused — the focus ring is back")
	}
	if got, want := shot(theme.ButtonFilled, true), shot(theme.ButtonFilled, false); same(got, want) {
		t.Error("focused Filled button paints identically to unfocused — the harness cannot see the ring")
	}
}
