package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroup_SwitchEqualWidths pins the switch layout contract: the
// granted width divides into equal segments regardless of label length, so
// a 2- or 3-state switch reads as one pill track, not natural-width pills.
func TestButtonGroup_SwitchEqualWidths(t *testing.T) {
	bg := NewSwitchGroup("sw", "Comfort", "Standard", "Sport")
	if !bg.isPill() {
		t.Fatal("NewSwitchGroup is not a pill")
	}
	bg.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 48})
	widths := []int{
		bg.EntryBounds(0).W,
		bg.EntryBounds(1).W,
		bg.EntryBounds(2).W,
	}
	if widths[0] != 100 || widths[1] != 100 || widths[2] != 100 {
		t.Fatalf("segment widths=%v, want [100 100 100]", widths)
	}
	if got := bg.EntryBounds(0).X; got != 0 {
		t.Fatalf("first segment X=%d, want 0", got)
	}
	if got := bg.EntryBounds(2).X + bg.EntryBounds(2).W; got != 300 {
		t.Fatalf("last segment right edge=%d, want 300", got)
	}
}

// TestButtonGroup_SwitchSegmentChrome pins the switch styling contract: the
// group owns the chrome (track fill), so members paint transparent
// backgrounds with dim rest labels and full-strength checked labels.
func TestButtonGroup_SwitchSegmentChrome(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On")
	bg.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 40})
	tk := theme.Active().Tokens
	if got := bg.switchTrackColor(); got != tk.SurfaceVariant {
		t.Fatalf("track=%v, want SurfaceVariant %v", got, tk.SurfaceVariant)
	}
	off, on := bg.Button(0), bg.Button(1)
	if off.NormalStyle == nil || off.NormalStyle.BackgroundColor == nil ||
		off.NormalStyle.BackgroundColor.A != 0 {
		t.Fatal("switch member rest background is not transparent")
	}
	if off.NormalStyle.TextColor == nil || *off.NormalStyle.TextColor != tk.OnSurfaceVariant {
		t.Fatalf("switch rest label=%v, want OnSurfaceVariant %v",
			off.NormalStyle.TextColor, tk.OnSurfaceVariant)
	}
	bg.Select(1)
	if !on.Checked() || off.Checked() {
		t.Fatal("after Select(1): want only On checked")
	}
	if on.CheckedStyle == nil || on.CheckedStyle.TextColor == nil ||
		*on.CheckedStyle.TextColor != tk.OnSurface {
		t.Fatal("switch checked label is not OnSurface")
	}
}

// TestButtonGroup_SwitchRestsAtNoneOnlyWithAllowNone pins the switch's rest
// state: a switch fresh from the constructor holds its first option
// (member 0 checked), and the none state is reachable only once the author
// sets AllowNone and deselects.
func TestButtonGroup_SwitchRestsAtNoneOnlyWithAllowNone(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On")
	if bg.Active() != 0 {
		t.Fatalf("Active=%d at rest, want 0", bg.Active())
	}
	if !bg.Button(0).Checked() {
		t.Fatal("member 0 not checked at rest")
	}
	bg.AllowNone = true
	bg.Deselect()
	if bg.Active() != -1 {
		t.Fatalf("Active=%d after AllowNone+Deselect, want -1", bg.Active())
	}
	for i := 0; i < bg.Len(); i++ {
		if b := bg.Button(i); b != nil && b.Checked() {
			t.Fatalf("member %d checked after AllowNone+Deselect, want all unchecked", i)
		}
	}
}

// TestButtonGroup_SwitchVariantSetsLook pins the Switch builtin: the pill
// look with AllowNone off, so 2+ destinations behave as a pill switch that
// starts on its first option.
func TestButtonGroup_SwitchVariantSetsLook(t *testing.T) {
	bg := NewButtonGroup("swv", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Switch"); err != nil {
		t.Fatalf("ApplyVariant Switch: %v", err)
	}
	if bg.Look != ButtonGroupSwitch {
		t.Fatalf("Switch variant Look=%v, want Switch", bg.Look)
	}
	if bg.AllowNone {
		t.Fatal("Switch variant left AllowNone=true, want false")
	}
	if bg.Variant != theme.ButtonOutlined {
		t.Fatalf("Switch variant Variant=%v, want Outlined", bg.Variant)
	}
	if !bg.isPill() {
		t.Fatal("Switch variant is not a pill")
	}
}

// TestButtonGroup_SegmentedVariantIsClassic pins the Segmented builtin: the
// one-outline strip (no pill), single-select that stays 1-hot.
func TestButtonGroup_SegmentedVariantIsClassic(t *testing.T) {
	bg := NewButtonGroup("sgv", theme.ButtonFilled)
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Segmented"); err != nil {
		t.Fatalf("ApplyVariant Segmented: %v", err)
	}
	if bg.Look != ButtonGroupSegmented {
		t.Fatalf("Segmented variant Look=%v, want Segmented", bg.Look)
	}
	if bg.AllowNone {
		t.Fatal("Segmented variant left AllowNone=true, want false (single-select stays 1-hot)")
	}
	if bg.Variant != theme.ButtonOutlined {
		t.Fatalf("Segmented variant Variant=%v, want Outlined", bg.Variant)
	}
	if bg.isPill() {
		t.Fatal("Segmented variant is a pill, want the outlined strip")
	}
	if !bg.isSegmented() {
		t.Fatal("Segmented variant is not a segmented strip")
	}
}

// TestButtonGroup_EnumVariantResetsLook pins deterministic switching: moving
// off Switch onto an enum face lands the Actions look, so a lingering Switch
// look can never dress a Filled rail as a pill.
func TestButtonGroup_EnumVariantResetsLook(t *testing.T) {
	bg := NewSwitchGroup("sw", "Off", "On")
	if err := catalog.ApplyVariant(bg, "ButtonGroup", "Filled"); err != nil {
		t.Fatalf("ApplyVariant Filled: %v", err)
	}
	if bg.Look != ButtonGroupActions {
		t.Fatalf("Filled variant Look=%v, want Actions", bg.Look)
	}
	if bg.isPill() {
		t.Fatal("Filled rail is a pill, want solid segments")
	}
	if bg.isSegmented() {
		t.Fatal("Filled rail is a segmented strip, want solid segments")
	}
}
