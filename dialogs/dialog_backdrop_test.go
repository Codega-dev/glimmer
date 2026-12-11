package dialogs

import (
	"testing"
)

func TestDialog_BackdropBlurDefaultsOff(t *testing.T) {
	d := NewDialog("d")
	if d.BackdropBlur {
		t.Errorf("BackdropBlur must default to false")
	}
}

func TestDialog_BackdropBlurFlagSticks(t *testing.T) {
	d := NewDialog("d")
	d.BackdropBlur = true
	if !d.BackdropBlur {
		t.Errorf("BackdropBlur should retain assignment")
	}
}

func TestDialog_ScreenSizeRemembersShowSize(t *testing.T) {
	d := NewDialog("d")
	if w, h := d.ScreenSize(); w != 0 || h != 0 {
		t.Fatalf("ScreenSize before Show = %d,%d, want 0,0", w, h)
	}
	d.Show(1280, 800)
	defer d.Close()
	if w, h := d.ScreenSize(); w != 1280 || h != 800 {
		t.Errorf("ScreenSize after Show = %d,%d, want 1280,800", w, h)
	}
}

func TestDialog_ScrimCoversShowSize(t *testing.T) {
	d := NewDialog("d")
	d.Show(1280, 800)
	defer d.Close()
	// The backdrop must cover the whole passed screen: a smaller scrim
	// leaves a visible seam where the dimming ends mid-screen.
	b := d.bgClicker.Bounds()
	if b.W != 1280 || b.H != 800 {
		t.Errorf("scrim bounds = %dx%d, want 1280x800", b.W, b.H)
	}
}
