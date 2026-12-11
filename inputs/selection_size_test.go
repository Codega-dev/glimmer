package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func installSelectionTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	primary := color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff}
	error := color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:          primary,
			OnPrimary:        on,
			OnSurface:        on,
			OnSurfaceVariant: on,
			Error:            error,
			OnError:          on,
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestCheckbox_SmallShrinksRowAndBox(t *testing.T) {
	installSelectionTheme(t)
	med := NewCheckbox("c", []string{"a", "b"})
	medH := med.Measure(render.Constraints{}).H
	medBox := med.boxSize()
	small := NewCheckbox("c2", []string{"a", "b"})
	small.Size = SelectableSizeSmall
	smallH := small.Measure(render.Constraints{}).H
	smallBox := small.boxSize()
	if smallH >= medH {
		t.Errorf("Small Checkbox should shrink height: med=%d small=%d", medH, smallH)
	}
	if smallBox >= medBox {
		t.Errorf("Small Checkbox should shrink box: med=%d small=%d", medBox, smallBox)
	}
}

func TestCheckbox_ExplicitRowHeightWinsOverSize(t *testing.T) {
	installSelectionTheme(t)
	c := NewCheckbox("c", []string{"a"})
	c.RowHeightMult = 16
	c.Size = SelectableSizeSmall
	if got := c.effectiveRowHeight(); got != 64 {
		t.Errorf("explicit RowHeightMult should override Size, got %d", got)
	}
}

func TestRadio_SmallShrinksRing(t *testing.T) {
	installSelectionTheme(t)
	med := NewRadioButton("r", []string{"a", "b"})
	small := NewRadioButton("r2", []string{"a", "b"})
	small.Size = SelectableSizeSmall
	if small.outerD() >= med.outerD() {
		t.Errorf("Small Radio should shrink outer ring: med=%d small=%d",
			med.outerD(), small.outerD())
	}
	if small.innerD() >= med.innerD() {
		t.Errorf("Small Radio should shrink inner dot: med=%d small=%d",
			med.innerD(), small.innerD())
	}
}

func TestRadio_ColorPickedFromTokenPair(t *testing.T) {
	installSelectionTheme(t)
	r := NewRadioButton("r", []string{"a"})
	r.Color = WidgetColorError
	_, bg := tokenPair(r.Color)
	if bg.R == 0 && bg.G == 0 && bg.B == 0 {
		t.Errorf("WidgetColorError should resolve to a non-zero token")
	}
}

func TestWidgetColor_PrimaryDefaultMatchesTokens(t *testing.T) {
	installSelectionTheme(t)
	fg, bg := tokenPair(WidgetColorPrimary)
	if bg.R == 0 && bg.G == 0 && bg.B == 0 {
		t.Errorf("WidgetColorPrimary should resolve to Tokens.Primary")
	}
	if fg.R == 0 && fg.G == 0 && fg.B == 0 {
		t.Errorf("WidgetColorPrimary should resolve OnPrimary as foreground")
	}
}
