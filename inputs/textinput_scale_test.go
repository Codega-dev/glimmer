package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestTextInputFilledPadding_TracksUIScale pins the one place this migration
// could skew. A labelled Filled field's value row must clear a floated label
// whose height depends on the CURRENT UI scale; the style table it replaced
// baked that height in once, at theme-build time. Derived at draw time it has
// to track the scale in force, so a field laid out after a scale change is not
// left with the previous scale's inset.
//
// Plan 690 moved the vertical geometry from the theme's Filled padding into
// fieldBoxGeom: the theme style carries horizontal insets only, and the frame
// stamps the top padding (the gap above the in-fill label strip) and puts the
// value row one Caption line below it (valuePadTop). So the field is built
// explicitly Filled and labelled, and the test reads the frame's resolved
// geometry rather than the theme table's.
func TestTextInputFilledPadding_TracksUIScale(t *testing.T) {
	applyDefaultTheme(t)
	t.Cleanup(func() { render.SetUIScale(1.0) })
	base := *theme.Active()

	type geom struct{ left, padTop, valueTop, cap int }
	// Tokens as the builder would scale them: geometry doubles with the scale.
	at := func(scale float64, spacing int) geom {
		render.SetUIScale(scale)
		th := base
		th.Tokens.SpacingBase = spacing
		theme.SetTheme(&th)
		ti := NewTextInput("scale")
		ti.SetVariant(theme.TextInputFilled)
		ti.SetLabel("Name")
		st := ti.themedStyle()
		return geom{st.Padding.Left, st.Padding.Top, ti.valuePadTop(st), fieldCaptionLineHeight()}
	}

	one := at(1.0, 4)
	two := at(2.0, 8)

	if two.left != one.left*2 {
		t.Errorf("filled left padding at 2x: got %d want %d", two.left, one.left*2)
	}
	if two.cap <= one.cap {
		t.Fatalf("precondition: the Caption line must grow with scale: 1x=%d 2x=%d", one.cap, two.cap)
	}
	if two.valueTop <= one.valueTop {
		t.Errorf("filled value row must move down with scale: 1x=%d 2x=%d", one.valueTop, two.valueTop)
	}
	// The value row starts exactly one floated (Caption) label line below the
	// top padding at each scale — the identity the baked-in table could only
	// satisfy by being rebuilt.
	for _, g := range []struct {
		name string
		geom
	}{{"1x", one}, {"2x", two}} {
		if g.valueTop != g.padTop+g.cap {
			t.Errorf("%s: value row top = %d, want top padding %d + Caption line %d", g.name, g.valueTop, g.padTop, g.cap)
		}
	}
}
