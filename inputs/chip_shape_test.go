package inputs_test

// Shape tests for Epic 1218.3: every ChipVariant is a pill (radius =
// height/2), including Outlined, reversing Plan 632's button-corner shape
// for Outlined chips. Runs under themes.Light() and themes.Dark().
//
// This file is package inputs_test (not inputs) so it can use the real
// reference themes: package inputs cannot import themes, which blank-imports
// inputs (an import cycle). Every assertion here uses the public Chip API.

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// withChipShapeThemes runs fn under the Light and Dark reference themes and
// restores the ambient theme afterward.
func withChipShapeThemes(t *testing.T, fn func(t *testing.T)) {
	t.Helper()
	for _, th := range []struct {
		name string
		mk   func() *theme.Theme
	}{
		{"light", themes.Light},
		{"dark", themes.Dark},
	} {
		t.Run(th.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th.mk())
			t.Cleanup(func() { theme.SetTheme(prev) })
			fn(t)
		})
	}
}

// TestChipEveryVariantIsAPill pins that every ChipVariant resolves
// render.Pill and draws with corner radius half the chip's height, in both
// reference themes. An Outlined chip's 1px outline curves away near the
// corners exactly like a Filled chip's.
func TestChipEveryVariantIsAPill(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		for _, variant := range []inputs.ChipVariant{
			inputs.ChipFilled,
			inputs.ChipOutlined,
			inputs.ChipSoft,
			inputs.ChipLabel,
		} {
			chip := inputs.NewChip("c", "label")
			chip.SetChipVariant(variant)
			chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
			if got := chip.Shape(); got != render.Pill {
				t.Errorf("variant %d Shape=%v, want Pill", variant, got)
			}
			if got, want := theme.ShapeRadius(chip.Shape(), 120, 32), 16; got != want {
				t.Errorf("variant %d resolved radius: got=%d, want=%d (half the height)", variant, got, want)
			}
			st := chip.Button.EffectiveStyle()
			if st == nil {
				t.Fatalf("variant %d has no effective style", variant)
			}
			if got, want := st.BorderRadius, 16; got != want {
				t.Errorf("variant %d radius: got=%d, want=%d", variant, got, want)
			}
		}

		// Small chips: radius is half of 24.
		for _, variant := range []inputs.ChipVariant{
			inputs.ChipFilled, inputs.ChipOutlined, inputs.ChipSoft, inputs.ChipLabel,
		} {
			chip := inputs.NewChip("cs", "label")
			chip.SetChipVariant(variant)
			chip.SetChipSize(inputs.ChipSizeSmall)
			chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 24})
			if got := chip.Shape(); got != render.Pill {
				t.Errorf("small variant %d Shape=%v, want Pill", variant, got)
			}
			if got, want := chip.Button.EffectiveStyle().BorderRadius, 12; got != want {
				t.Errorf("small variant %d radius: got=%d, want=%d", variant, got, want)
			}
		}

		// An Outlined chip draws like a pill: the outline curves away near
		// the corners, so the edge column is inked only around mid-height.
		chip := inputs.NewChip("co", "label")
		chip.SetChipVariant(inputs.ChipOutlined)
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		s := canvas.NewCPUSurface(120, 32)
		chip.Draw(s)
		img := s.Image()
		for _, y := range []int{6, 26} {
			if got := img.RGBAAt(0, y); got.A >= 0x40 {
				t.Errorf("outlined pill pixel (0,%d)=%v, want untouched (alpha < 0x40)", y, got)
			}
		}
		inked := 0
		for y := 0; y < 32; y++ {
			if img.RGBAAt(0, y).A >= 0x40 {
				inked++
			}
		}
		if inked > 12 {
			t.Errorf("outlined pill column-0 inked rows=%d, want <= 12 (curved away)", inked)
		}
		if got := img.RGBAAt(0, 16); got.A < 0x40 {
			t.Errorf("outlined pill mid-height pixel (0,16)=%v, want border ink", got)
		}
	})
}

// TestChipCallerShapeSurvivesVariantChange pins that a shape the caller set
// with SetShape is kept when ChipVariant changes: the automatic pill is
// applied only while the current shape is still the last automatic one.
func TestChipCallerShapeSurvivesVariantChange(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		chip := inputs.NewChip("c", "label")
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 16 {
			t.Fatalf("initial radius: got=%d, want=16", got)
		}

		chip.SetShape(render.Sharp)
		chip.Measure(render.Constraints{})
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Shape(); got != render.Sharp {
			t.Fatalf("after SetShape(Sharp): Shape=%v, want Sharp", got)
		}
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 0 {
			t.Fatalf("sharp chip radius: got=%d, want=0", got)
		}

		for _, variant := range []inputs.ChipVariant{
			inputs.ChipOutlined, inputs.ChipSoft, inputs.ChipLabel, inputs.ChipFilled,
		} {
			chip.SetChipVariant(variant)
			chip.Measure(render.Constraints{})
			chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
			if got := chip.Shape(); got != render.Sharp {
				t.Errorf("after variant %d: Shape=%v, want Sharp (caller shape kept)", variant, got)
			}
			if got := chip.Button.EffectiveStyle().BorderRadius; got != 0 {
				t.Errorf("variant %d radius: got=%d, want=0 (caller shape kept)", variant, got)
			}
		}
	})
}

// TestChipHeightsUnchanged pins that the shape rule moved no pixels
// vertically: Medium measures 32 and Small 24 in every variant.
func TestChipHeightsUnchanged(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		for _, variant := range []inputs.ChipVariant{
			inputs.ChipFilled, inputs.ChipOutlined, inputs.ChipSoft, inputs.ChipLabel,
		} {
			for _, size := range []inputs.ChipSize{inputs.ChipSizeMedium, inputs.ChipSizeSmall} {
				chip := inputs.NewChip("c", "label")
				chip.SetChipVariant(variant)
				chip.SetChipSize(size)
				want := 32
				if size == inputs.ChipSizeSmall {
					want = 24
				}
				if got := chip.Measure(render.Constraints{}).H; got != want {
					t.Errorf("variant %d size %d height: got=%d, want=%d", variant, size, got, want)
				}
			}
		}
	})
}
