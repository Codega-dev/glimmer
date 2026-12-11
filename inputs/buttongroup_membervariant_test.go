package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButtonGroup_MemberVariantStylesMembers pins child-variant picking: the
// group names one Button variant and every member wears it, instead of the
// group imperatively layering tones and corner snapshots onto each button.
// A member variant pinning Fill must show on all members even when the group
// carries its own conflicting tone.
func TestButtonGroup_MemberVariantStylesMembers(t *testing.T) {
	const vname = "TestMemberLook"
	fill := theme.ColorValueForColor(color.RGBA{R: 10, G: 20, B: 30, A: 255})
	catalog.RegisterVariant(catalog.Variant{
		Base: "Button", Name: vname,
		FieldOverrides: []catalog.FieldOverride{{Field: "Fill", Value: fill}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("Button", vname) })

	bg := NewButtonGroup("mg", theme.ButtonFilled)
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	// A conflicting group tone: legacy path would paint it onto every
	// member, so the variant fill showing through proves the variant owns
	// the look now.
	bg.Fill = theme.ColorValueForColor(color.RGBA{R: 200, G: 0, B: 0, A: 255})
	bg.rebuildConnectedStyles()

	bg.SetMemberVariant(vname)
	for i := 0; i < 2; i++ {
		if got := bg.Button(i).effFill(); got != fill {
			t.Errorf("member %d effFill=%v, want variant fill %v", i, got, fill)
		}
	}
}

// TestButtonGroup_MemberVariantEmptyKeepsLegacy pins the backward-compatible
// default: with no member variant named, the group's imperative tone
// layering still applies exactly as before. Tones land in the per-state
// snapshot styles (not the Fill field effFill reads), so assert the
// snapshot background.
func TestButtonGroup_MemberVariantEmptyKeepsLegacy(t *testing.T) {
	bg := NewButtonGroup("mg", theme.ButtonFilled)
	bg.AddButton("a", "A")
	red := color.RGBA{R: 200, G: 0, B: 0, A: 255}
	bg.Fill = theme.ColorValueForColor(red)
	bg.rebuildConnectedStyles()

	btn := bg.Button(0)
	if btn.NormalStyle == nil || btn.NormalStyle.BackgroundColor == nil {
		t.Fatal("legacy tone left no snapshot background on the member")
	}
	if got := *btn.NormalStyle.BackgroundColor; got != red {
		t.Errorf("member snapshot background=%v, want legacy group tone %v", got, red)
	}
}

// TestButtonGroup_MemberVariantYieldsToExplicitPin pins the precedence:
// a per-button M3 variant pin (the heterogeneous-preset path) wins over
// the group-picked child variant.
func TestButtonGroup_MemberVariantYieldsToExplicitPin(t *testing.T) {
	const vname = "TestMemberLookPinned"
	fill := theme.ColorValueForColor(color.RGBA{R: 10, G: 20, B: 30, A: 255})
	catalog.RegisterVariant(catalog.Variant{
		Base: "Button", Name: vname,
		FieldOverrides: []catalog.FieldOverride{{Field: "Fill", Value: fill}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("Button", vname) })

	bg := NewButtonGroup("mg", theme.ButtonFilled)
	bg.AddButton("a", "A")
	bg.AddButton("b", "B")
	if bg.variantOverride == nil {
		bg.variantOverride = map[*Button]theme.ButtonVariant{}
	}
	bg.variantOverride[bg.Button(0)] = theme.ButtonOutlined
	bg.SetMemberVariant(vname)

	if got := bg.Button(1).effFill(); got != fill {
		t.Errorf("unpinned member effFill=%v, want variant fill %v", got, fill)
	}
	if got := bg.Button(0).effFill(); got == fill {
		t.Errorf("pinned member effFill=%v, want the explicit %v pin to win over %v", got, theme.ButtonOutlined, fill)
	}
}
