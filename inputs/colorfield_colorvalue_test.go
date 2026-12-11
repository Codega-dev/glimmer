package inputs_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func withLight(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// The ColorValue seam is what lets a picker drive a StyleLayer slot: a value set
// on the field must come back as the same value, for both halves of the model.
func TestColorFieldColorValueRoundTrip(t *testing.T) {
	withLight(t)

	cases := []struct {
		name string
		in   theme.ColorValue
	}{
		{"theme token", theme.TokenColor(theme.ColorPrimary)},
		{"custom color", theme.LiteralColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff})},
		{"translucent custom color", theme.LiteralColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x80})},
	}
	for _, c := range cases {
		f := inputs.NewColorField("cf-" + c.name)
		f.ShowAlpha = true
		f.SetColorValue(c.in)
		if got := f.ColorValue(); got != c.in {
			t.Errorf("%s: ColorValue() = %+v, want %+v", c.name, got, c.in)
		}
	}
}

// A token-bound field must report the token, not the color it happens to
// resolve to — otherwise the binding is lost the moment a host reads it back.
func TestColorFieldTokenBindingSurvivesReadBack(t *testing.T) {
	withLight(t)

	f := inputs.NewColorField("cf-tok")
	f.SetColorValue(theme.TokenColor(theme.ColorPrimary))

	got := f.ColorValue()
	if !got.IsToken() {
		t.Fatalf("ColorValue() = %+v, want a token binding", got)
	}
	if got.Token != theme.ColorPrimary {
		t.Errorf("bound token = %q, want %q", got.Token, theme.ColorPrimary)
	}
	// The resolved color still matches the token's current value.
	if f.Color() != theme.Active().Tokens.Primary {
		t.Errorf("resolved color = %v, want Primary %v", f.Color(), theme.Active().Tokens.Primary)
	}
}

// Setting a literal must clear a previous token binding, so a "custom color"
// pick genuinely replaces a palette pick.
func TestColorFieldLiteralClearsTokenBinding(t *testing.T) {
	withLight(t)

	f := inputs.NewColorField("cf-clear")
	f.SetColorValue(theme.TokenColor(theme.ColorPrimary))
	custom := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	f.SetColorValue(theme.LiteralColor(custom))

	got := f.ColorValue()
	if got.IsToken() {
		t.Errorf("ColorValue() = %+v, want the token binding cleared", got)
	}
	if got.Literal != custom {
		t.Errorf("literal = %v, want %v", got.Literal, custom)
	}
}

// The ColorValue subscription is the host-facing change signal.
func TestColorFieldSubscribeColorValueChanged(t *testing.T) {
	withLight(t)

	f := inputs.NewColorField("cf-sub")
	var got []theme.ColorValue
	f.SubscribeColorValueChanged(func(v theme.ColorValue) { got = append(got, v) })

	f.SetColorValue(theme.TokenColor(theme.ColorError))
	f.SetColorValue(theme.LiteralColor(color.RGBA{R: 9, G: 9, B: 9, A: 0xff}))

	if len(got) != 2 {
		t.Fatalf("got %d notifications, want 2: %+v", len(got), got)
	}
	if !got[0].IsToken() || got[0].Token != theme.ColorError {
		t.Errorf("first notification = %+v, want the Error token", got[0])
	}
	if got[1].IsToken() {
		t.Errorf("second notification = %+v, want a literal", got[1])
	}
}
