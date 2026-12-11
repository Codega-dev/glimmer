package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonOpticalPad pins the optical-inset rule: a Text button's label sits
// inside its box by the resting style's horizontal padding, so OpticalPad
// returns that right padding (> 0); every variant that paints a container
// (a fill or a border) returns 0. (There is no Tonal variant in theme, so it
// has no case here.)
func TestButtonOpticalPad(t *testing.T) {
	mk := func(v theme.ButtonVariant) *Button {
		b := NewButton("optical", "OK")
		b.SetVariant(v)
		return b
	}

	text := mk(theme.ButtonText)
	pad := text.OpticalPad()
	if pad <= 0 {
		t.Fatalf("Text OpticalPad = %d, want > 0 (the label's inset)", pad)
	}
	// The pad is the resolved resting style's right padding — the label's own
	// inset — so a host pulling the box out by pad lands the label on its inset.
	if st := text.EffectiveStyle(); st == nil || pad != st.Padding.Right {
		t.Errorf("Text OpticalPad = %d, want resolved right padding %v", pad, st)
	}
	// A medium Text button measures 40px tall (10 units): the dialog's
	// dlgBtnHMult tracks this floor so its footer band matches the action row.
	if h := text.Measure(render.Constraints{MaxW: 1000}).H; h != theme.Active().Tokens.Space(10) {
		t.Errorf("medium Text button height = %d, want Space(10)", h)
	}

	for _, v := range []theme.ButtonVariant{theme.ButtonFilled, theme.ButtonOutlined, theme.ButtonElevated, theme.ButtonIcon} {
		if got := mk(v).OpticalPad(); got != 0 {
			t.Errorf("variant %v OpticalPad = %d, want 0 (paints a container)", v, got)
		}
	}
}
