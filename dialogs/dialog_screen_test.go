package dialogs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestDialog_ReopensOnTheSameScreen: a dialog that belongs to no page comes back at the
// place it was first shown at.
func TestDialog_ReopensOnTheSameScreen(t *testing.T) {
	d := NewDialog("d")
	d.SetContent(newFakeContent("body", 200, 60))
	d.Show(1400, 900)
	first := d.Bounds()
	d.Close()
	d.Open()
	if got := d.Bounds(); got != first {
		t.Fatalf("reopened at %+v, first at %+v", got, first)
	}
}

// TestDialog_OpenInADialogUsesItsScreen: a dialog opened from a widget of another one is
// placed on the screen, not in the other's card, while that one is open and after it closed.
func TestDialog_OpenInADialogUsesItsScreen(t *testing.T) {
	outer := NewDialog("outer")
	inner := core.NewBaseWidget("inner")
	outer.AddChild(inner)
	outer.Show(1400, 900)
	for _, state := range []string{"open", "closed"} {
		if state == "closed" {
			outer.Close()
		}
		d := NewDialog("d")
		d.SetContent(newFakeContent("body", 200, 60))
		d.OpenIn(inner)
		if w, h := d.ScreenSize(); w != 1400 || h != 900 {
			t.Fatalf("from an %s dialog: shown on a screen of %dx%d", state, w, h)
		}
		d.Close()
	}
}
