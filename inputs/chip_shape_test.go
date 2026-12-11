package inputs_test

// Shape tests for Plan 632: an Outlined chip takes the button corner shape
// (ShapeInherit, Soft = 8px in the reference themes) while a Filled chip stays
// a pill (radius = height/2). Runs under themes.Light() and themes.Dark().
//
// This file is package inputs_test (not inputs) so it can use the real
// reference themes: package inputs cannot import themes, which blank-imports
// inputs (an import cycle). Every assertion here uses the public Chip API.

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// closeRGB reports whether a and b match per channel within AA round-trip
// tolerance: un-premultiplying a half-covered border pixel can move a channel
// by ~1.
func closeRGB(a, b color.RGBA) bool {
	d := func(x, y uint8) int {
		n := int(x) - int(y)
		if n < 0 {
			return -n
		}
		return n
	}
	return d(a.R, b.R) <= 2 && d(a.G, b.G) <= 2 && d(a.B, b.B) <= 2
}

// withChipShapeThemes runs fn under the Light and Dark reference themes and
// restores the ambient theme afterward. Both resolve ShapeInherit to Soft
// (8px), so the outlined-chip assertions hold in either mode.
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

// TestOutlinedChipHasButtonCorners pins the Plan 632 shape: an Outlined
// Medium chip laid out at 120x32 resolves its corners from ShapeInherit (the
// theme Shape token, the same role a Button uses: 8px), matching an Outlined
// Medium Button at 120x40. On a CPU surface, the 1px centred outline stroke
// leaves the pixel just inside the edge untouched, so probes sit on the edge
// column; image.RGBA stores premultiplied channels, so colour is compared
// after un-premultiplying. The straight-run length discriminates the shapes:
// an 8px corner keeps column 0 inked from the end of the top arc to the
// start of the bottom arc, while a pill (r = 16 here) curves away sooner.
func TestOutlinedChipHasButtonCorners(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		chip := inputs.NewChip("c", "label")
		chip.SetChipVariant(inputs.ChipOutlined)
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})

		button := inputs.NewButton("b", "button")
		button.SetVariant(theme.ButtonOutlined)
		button.SetSize(theme.ButtonSizeMedium)
		button.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})

		if got, want := theme.ShapeRadius(render.ShapeInherit, 120, 32), 8; got != want {
			t.Errorf("chip ShapeInherit resolved radius: got=%d, want=%d", got, want)
		}
		if got, want := theme.ShapeRadius(button.Shape(), 120, 40), 8; got != want {
			t.Errorf("button ShapeInherit resolved radius: got=%d, want=%d", got, want)
		}

		cs := chip.Button.EffectiveStyle()
		if cs == nil {
			t.Fatal("outlined chip has no effective style")
		}
		if got, want := cs.BorderRadius, 8; got != want {
			t.Errorf("outlined chip radius: got=%d, want=%d", got, want)
		}

		bs := button.EffectiveStyle()
		if bs == nil {
			t.Fatal("button has no effective style")
		}
		if got, want := bs.BorderRadius, 8; got != want {
			t.Errorf("outlined button radius: got=%d, want=%d", got, want)
		}

		s := canvas.NewCPUSurface(120, 32)
		chip.Draw(s)
		img := s.Image()
		border := theme.Active().Tokens.Outline
		// The edge-straddling column carries partial coverage of the border
		// stroke over a transparent fill: un-premultiply before comparing.
		unpremul := func(px color.RGBA) color.RGBA {
			if px.A == 0 {
				return px
			}
			a := uint32(px.A)
			return color.RGBA{
				R: uint8(uint32(px.R) * 255 / a),
				G: uint8(uint32(px.G) * 255 / a),
				B: uint8(uint32(px.B) * 255 / a),
				A: 255,
			}
		}
		closeBorder := func(px color.RGBA) bool {
			return px.A >= 0x40 && closeRGB(unpremul(px), border)
		}
		// Mid-height is a straight run for both shapes: the edge column
		// carries border ink.
		if px := img.RGBAAt(0, 16); !closeBorder(px) {
			t.Errorf("outlined chip mid-height pixel (0,16)=%v, want border colour %v", px, border)
		}
		// Toward the corners the 8px arc still hugs the edge while a pill
		// (r = 16) has curved away: (0,6) and (0,26) carry border ink.
		for _, y := range []int{6, 26} {
			if px := img.RGBAAt(0, y); !closeBorder(px) {
				t.Errorf("outlined chip near-corner pixel (0,%d)=%v, want border colour %v", y, px, border)
			}
		}
		// Straight-run length over the whole left column: an 8px corner
		// stays inked from the end of the top arc to the start of the
		// bottom arc (about 22 of 32 rows).
		inked := 0
		for y := 0; y < 32; y++ {
			if img.RGBAAt(0, y).A >= 0x40 {
				inked++
			}
		}
		if inked < 20 {
			t.Errorf("outlined chip column-0 inked rows=%d, want >= 20 (straight sides)", inked)
		}
		if got := img.RGBAAt(1, 16); got.A != 0 {
			t.Errorf("outlined chip pixel (1,16)=%v, want untouched fill (alpha 0)", got)
		}
		// Counterfactual: the same outlined chip forced to a pill outline
		// curves away sooner — the near-corner pixels are untouched and the
		// inked column-0 run covers only mid-height (about 10 of 32 rows).
		// The variant change is laid out first so syncShape records the
		// Outlined role; the later SetShape(Pill) then differs from the
		// recorded role and is kept as caller-owned.
		pill := inputs.NewChip("cp", "label")
		pill.SetChipVariant(inputs.ChipOutlined)
		pill.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		pill.SetShape(render.Pill)
		pill.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		sp := canvas.NewCPUSurface(120, 32)
		pill.Draw(sp)
		pimg := sp.Image()
		for _, y := range []int{6, 26} {
			if got := pimg.RGBAAt(0, y); got.A >= 0x40 {
				t.Errorf("pill-outline pixel (0,%d)=%v, want untouched (alpha < 0x40)", y, got)
			}
		}
		pillInked := 0
		for y := 0; y < 32; y++ {
			if pimg.RGBAAt(0, y).A >= 0x40 {
				pillInked++
			}
		}
		if pillInked > 12 {
			t.Errorf("pill-outline column-0 inked rows=%d, want <= 12 (curved away)", pillInked)
		}
	})
}

// TestFilledChipStaysPill pins that a Filled chip of both sizes resolves
// radius = height/2 (a full pill), untouched by the theme shape token.
func TestFilledChipStaysPill(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		med := inputs.NewChip("c", "label")
		med.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := med.Shape(); got != render.Pill {
			t.Errorf("filled medium chip Shape=%v, want Pill", got)
		}
		ms := med.Button.EffectiveStyle()
		if ms == nil {
			t.Fatal("filled medium chip has no effective style")
		}
		if got, want := ms.BorderRadius, 16; got != want {
			t.Errorf("filled medium chip radius: got=%d, want=%d", got, want)
		}

		small := inputs.NewChip("cs", "label")
		small.SetChipSize(inputs.ChipSizeSmall)
		small.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 24})
		if got := small.Shape(); got != render.Pill {
			t.Errorf("filled small chip Shape=%v, want Pill", got)
		}
		ss := small.Button.EffectiveStyle()
		if ss == nil {
			t.Fatal("filled small chip has no effective style")
		}
		if got, want := ss.BorderRadius, 12; got != want {
			t.Errorf("filled small chip radius: got=%d, want=%d", got, want)
		}
	})
}

// TestChipShapeFollowsVariantChange pins that a later ChipVariant change
// re-resolves on the next Measure (syncShape runs in applyChipStyles): Filled
// to Outlined resolves 8, and back to Filled restores the pill.
func TestChipShapeFollowsVariantChange(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		chip := inputs.NewChip("c", "label")
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 16 {
			t.Fatalf("filled chip initial radius: got=%d, want=16", got)
		}

		chip.SetChipVariant(inputs.ChipOutlined)
		chip.Measure(render.Constraints{})
		if got := chip.Shape(); got != render.ShapeInherit {
			t.Errorf("after variant change + Measure: Shape=%v, want ShapeInherit", got)
		}
		if got, want := theme.ShapeRadius(chip.Shape(), 120, 32), 8; got != want {
			t.Errorf("outlined chip resolved radius: got=%d, want=%d", got, want)
		}
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 8 {
			t.Errorf("outlined chip radius after variant change: got=%d, want=8", got)
		}

		chip.SetChipVariant(inputs.ChipFilled)
		chip.Measure(render.Constraints{})
		if got := chip.Shape(); got != render.Pill {
			t.Errorf("after restoring Filled + Measure: Shape=%v, want Pill", got)
		}
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 16 {
			t.Errorf("filled chip restored radius: got=%d, want=16", got)
		}
	})
}

// TestChipCallerShapeWins pins that a caller's own SetShape is kept for good:
// SetShape(Sharp) on an Outlined chip keeps radius 0 across a variant change.
func TestChipCallerShapeWins(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		chip := inputs.NewChip("c", "label")
		chip.SetChipVariant(inputs.ChipOutlined)
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 8 {
			t.Fatalf("outlined chip initial radius: got=%d, want=8", got)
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

		chip.SetChipVariant(inputs.ChipFilled)
		chip.Measure(render.Constraints{})
		chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
		if got := chip.Shape(); got != render.Sharp {
			t.Errorf("after variant change: Shape=%v, want Sharp (caller shape kept)", got)
		}
		if got := chip.Button.EffectiveStyle().BorderRadius; got != 0 {
			t.Errorf("chip radius after variant change: got=%d, want=0 (caller shape kept)", got)
		}
	})
}

// TestChipHeightsUnchanged pins that the shape change moved no pixels
// vertically: Medium measures 32 and Small 24 in both variants.
func TestChipHeightsUnchanged(t *testing.T) {
	withChipShapeThemes(t, func(t *testing.T) {
		for _, variant := range []inputs.ChipVariant{inputs.ChipFilled, inputs.ChipOutlined} {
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
