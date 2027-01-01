package inputs_test

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Both setters give a button with a text the same icon, in the size of a button's.
func TestSetIconNameOnALabelledButton(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	named, started := inputs.NewButton("named", "Edit"), inputs.NewButton("started", "Edit")
	named.SetIconName(theme.IconEdit)
	started.SetStartIcon(theme.IconEdit)
	c := render.Constraints{MaxW: 400, MaxH: 100}
	if n, s := named.Measure(c), started.Measure(c); n != s {
		t.Errorf("the button is %v, want %v", n, s)
	}
}

func TestSetIconNameEmptyClearsIconVariant(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("icon", "")
	b.SetVariant(theme.ButtonIcon)
	b.SetIconName(theme.IconEdit)
	if b.Label.Icon == nil {
		t.Fatal("SetIconName(IconEdit) left Label.Icon nil, want a resolved icon")
	}
	b.SetIconName("")
	if b.Label.IconName != "" {
		t.Errorf("Label.IconName = %q after SetIconName(\"\"), want \"\"", b.Label.IconName)
	}
	if b.Label.Icon != nil {
		t.Error("Label.Icon still set after SetIconName(\"\"), want nil")
	}
	b.Layout(render.Rect{X: 0, Y: 0, W: 48, H: 48})
	if b.Label.Icon != nil {
		t.Error("Layout brought Label.Icon back after SetIconName(\"\"), want nil")
	}
}

func TestSetIconNameEmptyClearsCloseVariant(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("close", "")
	b.SetVariant(theme.ButtonClose)
	b.SetIconName(theme.IconEdit)
	if b.Label.Icon == nil {
		t.Fatal("SetIconName(IconEdit) left Label.Icon nil, want a resolved icon")
	}
	b.SetIconName("")
	if b.Label.Icon != nil {
		t.Error("Label.Icon still set after SetIconName(\"\"), want nil")
	}
}

func TestSetIconNameEmptyClearsLabelledButton(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("labelled", "Edit")
	b.SetIconName(theme.IconEdit)
	if b.Label.Icon == nil {
		t.Fatal("SetIconName(IconEdit) left Label.Icon nil, want a resolved icon")
	}
	b.SetIconName("")
	if b.Label.Icon != nil {
		t.Error("Label.Icon still set after SetIconName(\"\"), want nil")
	}
}

func TestIconVariantKeepsUnnamedIcon(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("unnamed", "")
	b.SetVariant(theme.ButtonIcon)
	b.Label.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	b.SetVariant(theme.ButtonIcon)
	b.SetSize(theme.ButtonSizeLarge)
	b.Layout(render.Rect{X: 0, Y: 0, W: 48, H: 48})
	if b.Label.Icon == nil {
		t.Error("unnamed Label.Icon was cleared by SetVariant/SetSize/Layout, want it kept")
	}
}
