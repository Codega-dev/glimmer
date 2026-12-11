package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// outOfRange reports whether v falls outside [Min, Max]. Returns false
// when bounds are unset (Min == Max).
func (n *NumberInput) outOfRange(v float64) bool {
	if n.Max <= n.Min {
		return false
	}
	return v < n.Min || v > n.Max
}

func installNumberTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:          color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
			OnPrimary:        on,
			OnSurface:        on,
			OnSurfaceVariant: on,
			Error:            color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff},
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestNumberInput_OutOfRangeTypingFlagsError(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.Min, n.Max = 0, 10
	if n.outOfRange(15) != true {
		t.Errorf("15 should be out of range [0,10]")
	}
	if n.outOfRange(5) != false {
		t.Errorf("5 should be in range [0,10]")
	}
	if n.outOfRange(-1) != true {
		t.Errorf("-1 should be out of range [0,10]")
	}
}

func TestNumberInput_UnboundedRangeNeverOutOfRange(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	// Min == Max == 0 means unbounded.
	if n.outOfRange(99999) {
		t.Errorf("unbounded range should accept any value")
	}
}

func TestNumberInput_HelperRowGrowsHeight(t *testing.T) {
	installNumberTheme(t)
	bare := NewNumberInput("n")
	bareH := bare.Measure(render.Constraints{}).H
	withHelper := NewNumberInput("n2")
	withHelper.SetHelperText("Pick a value between 0 and 100")
	helperH := withHelper.Measure(render.Constraints{}).H
	if helperH <= bareH {
		t.Errorf("HelperText should grow height: bare=%d helper=%d", bareH, helperH)
	}
}

func TestNumberInput_EffectiveErrorTextDerivedFromBounds(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.Min, n.Max = 0, 10
	n.SetError(true)
	if got := n.effectiveErrorText(); got == "" {
		t.Errorf("derived error text should be non-empty when bounds are set")
	}
	n.SetErrorText("custom")
	if got := n.effectiveErrorText(); got != "custom" {
		t.Errorf("ErrorText should win over derived message, got %q", got)
	}
}
