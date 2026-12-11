package dialogs

import (
	"testing"
)

// TestDialog_VariantDefaultsToCentered pins the zero value: existing callers
// that never touch Variant keep the legacy centred-modal behaviour.
func TestDialog_VariantDefaultsToCentered(t *testing.T) {
	d := NewDialog("d")
	if d.Variant != DialogCentered {
		t.Errorf("new Dialog Variant should be DialogCentered, got %d", d.Variant)
	}
	if got := d.effectiveVariant(); got != DialogCentered {
		t.Errorf("effectiveVariant should be DialogCentered, got %d", got)
	}
}

// TestDialog_VariantFullScreenSizesToViewport wires the selector into the
// sizing path.
func TestDialog_VariantFullScreenSizesToViewport(t *testing.T) {
	d := NewDialog("d")
	d.SetContent(newFakeContent("c", 200, 100))
	d.Variant = DialogFullScreen
	d.Show(1000, 600)
	b := d.Bounds()
	if b.X != 0 || b.Y != 0 || b.W != 1000 || b.H != 600 {
		t.Errorf("DialogFullScreen should cover the viewport, got %+v", b)
	}
}

// TestDialog_VariantAnchorBottomDocksToEdge wires the selector into the
// edge-anchored path.
func TestDialog_VariantAnchorBottomDocksToEdge(t *testing.T) {
	d := NewDialog("d")
	d.SetContent(newFakeContent("c", 200, 100))
	d.Variant = DialogAnchorBottom
	d.Show(1000, 600)
	b := d.Bounds()
	if b.W != 1000 {
		t.Errorf("DialogAnchorBottom should span full width, got %+v", b)
	}
	if b.Y+b.H != 600 {
		t.Errorf("DialogAnchorBottom should dock to the bottom edge, got %+v", b)
	}
}

// TestDialog_SetVariantSwitchesPresentation covers the setter.
func TestDialog_SetVariantSwitchesPresentation(t *testing.T) {
	d := NewDialog("d")
	d.SetVariant(DialogFullScreen)
	if got := d.effectiveVariant(); got != DialogFullScreen {
		t.Errorf("effectiveVariant should be DialogFullScreen after SetVariant, got %d", got)
	}
	d.SetVariant(DialogCentered)
	if got := d.effectiveVariant(); got != DialogCentered {
		t.Errorf("effectiveVariant should be DialogCentered after SetVariant, got %d", got)
	}
}
