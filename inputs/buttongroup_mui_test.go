package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestButtonGroup_SetSizePropagatesToButtons(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	a := bg.AddButton("a", "A")
	b := bg.AddButton("b", "B")
	bg.SetSize(theme.ButtonSizeSmall)
	if a.Size != theme.ButtonSizeSmall || b.Size != theme.ButtonSizeSmall {
		t.Errorf("SetSize should set every button's Size, got a=%v b=%v", a.Size, b.Size)
	}
}

func TestButtonGroup_SetEnabledPropagatesToButtons(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	a := bg.AddButton("a", "A")
	b := bg.AddButton("b", "B")
	bg.SetEnabled(false)
	if a.Enabled || b.Enabled {
		t.Errorf("SetEnabled(false) should disable every button, got a.Enabled=%v b.Enabled=%v", a.Enabled, b.Enabled)
	}
	if bg.Enabled() {
		t.Errorf("Enabled() should report false after SetEnabled(false)")
	}
	bg.SetEnabled(true)
	if !a.Enabled || !b.Enabled {
		t.Errorf("SetEnabled(true) should re-enable every button")
	}
}

func TestButtonGroup_NewButtonInheritsGroupSizeAndEnabled(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	bg.SetSize(theme.ButtonSizeLarge)
	bg.SetEnabled(false)
	c := bg.AddButton("c", "C")
	if c.Size != theme.ButtonSizeLarge {
		t.Errorf("new button should inherit group Size, got %v", c.Size)
	}
	if c.Enabled {
		t.Errorf("new button should inherit group enabled state")
	}
}

func TestButtonGroup_SetColorChangesButtonStyles(t *testing.T) {
	bg := NewButtonGroup("bg", theme.ButtonFilled)
	a := bg.AddButton("a", "A")
	prev := a.NormalStyle
	bg.SetColor(WidgetColorError)
	if a.NormalStyle == prev {
		t.Errorf("SetColor should rebuild per-button styles (NormalStyle pointer should change)")
	}
}
