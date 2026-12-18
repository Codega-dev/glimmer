package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestImageDisplayedRect pins the rect an Image paints its Source into after
// Fit and Align — the rect frostTarget intersects with a frosted Container's
// bounds. A 200x100 Source in a 100x100 Image: Contain centres a 100x50 rect
// vertically, Fill covers the whole bounds, and a nil Source (or a placeholder
// state) reports the zero Rect.
func TestImageDisplayedRect(t *testing.T) {
	theme.SetTheme(themes.Light())
	src := image.NewRGBA(image.Rect(0, 0, 200, 100))

	laid := func(fit inputs.ImageFit, align inputs.ImageAlign, b render.Rect) *inputs.Image {
		img := inputs.NewImage("img-dr", src)
		img.SetVariant(fit)
		img.Align = align
		img.Measure(render.Constraints{MaxW: b.W, MaxH: b.H})
		img.Layout(b)
		return img
	}

	// Contain: 200x100 at scale 0.5 is 100x50, centred in the 100x100
	// bounds — 25px of slack above and below.
	got := laid(inputs.FitContain, inputs.ImageAlignCenter, render.Rect{X: 0, Y: 0, W: 100, H: 100}).DisplayedRect()
	if want := (render.Rect{X: 0, Y: 25, W: 100, H: 50}); got != want {
		t.Errorf("FitContain centred: DisplayedRect = %v, want %v", got, want)
	}

	// Fill: each axis scales independently to the full bounds.
	got = laid(inputs.FitFill, inputs.ImageAlignCenter, render.Rect{X: 0, Y: 0, W: 100, H: 100}).DisplayedRect()
	if want := (render.Rect{X: 0, Y: 0, W: 100, H: 100}); got != want {
		t.Errorf("FitFill: DisplayedRect = %v, want %v", got, want)
	}

	// The rect lives in the same coordinates as Bounds(): an offset bounds
	// offsets the rect too.
	got = laid(inputs.FitContain, inputs.ImageAlignCenter, render.Rect{X: 10, Y: 20, W: 100, H: 100}).DisplayedRect()
	if want := (render.Rect{X: 10, Y: 45, W: 100, H: 50}); got != want {
		t.Errorf("offset bounds: DisplayedRect = %v, want %v", got, want)
	}

	// Align moves the rect within the bounds: top-aligned Contain keeps the
	// 25px of slack at the bottom.
	got = laid(inputs.FitContain, inputs.ImageAlignTop, render.Rect{X: 0, Y: 0, W: 100, H: 100}).DisplayedRect()
	if want := (render.Rect{X: 0, Y: 0, W: 100, H: 50}); got != want {
		t.Errorf("FitContain top: DisplayedRect = %v, want %v", got, want)
	}

	// A nil Source has nothing to display.
	nilImg := inputs.NewImage("img-dr-nil", nil)
	nilImg.SetVariant(inputs.FitContain)
	nilImg.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	nilImg.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	if got := nilImg.DisplayedRect(); got != (render.Rect{}) {
		t.Errorf("nil Source: DisplayedRect = %v, want the zero Rect", got)
	}

	// While the widget shows a placeholder instead of the source — loading —
	// the rect is zero too.
	loading := inputs.NewImage("img-dr-loading", nil)
	loading.SetVariant(inputs.FitContain)
	loading.Loading = true
	loading.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	loading.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	if got := loading.DisplayedRect(); got != (render.Rect{}) {
		t.Errorf("loading: DisplayedRect = %v, want the zero Rect", got)
	}
}
