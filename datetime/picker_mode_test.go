package datetime

import (
	"image"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/imagediff"
	"github.com/ricochet2200/glimmer/render"
)

// renderPicker lays w out in a fixed box and draws it on a headless CPU
// surface.
func renderPicker(w core.Widget) image.Image {
	const width, height = 320, 360
	w.Layout(render.Rect{W: width, H: height})
	surf := canvas.NewCPUSurface(width, height)
	w.Draw(surf)
	return surf.Image()
}

// TestDatePicker_WithModeMatchesPerModeConstructor pins the per-mode
// constructors as the long form of NewDatePicker(id).WithMode(mode): the same
// id and value must paint pixel-identically.
func TestDatePicker_WithModeMatchesPerModeConstructor(t *testing.T) {
	day := time.Date(2026, time.May, 28, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name string
		mode Mode
		long func(id string) *DatePicker
	}{
		{"desktop", Desktop, NewDatePickerDesktop},
		{"mobile", Mobile, NewDatePickerMobile},
		{"static", Static, NewDatePickerStatic},
	} {
		t.Run(tc.name, func(t *testing.T) {
			long := tc.long("dp")
			long.SetValue(day)
			short := NewDatePicker("dp").WithMode(tc.mode)
			short.SetValue(day)
			if short.Mode != tc.mode {
				t.Fatalf("Mode = %v; want %v", short.Mode, tc.mode)
			}
			rep := imagediff.Compare(renderPicker(short), renderPicker(long), imagediff.Tolerance{})
			if rep.Changed() {
				t.Errorf("WithMode(%v) differs from the per-mode constructor: %d of %d pixels changed",
					tc.mode, rep.ChangedPixels, rep.TotalPixels)
			}
		})
	}
}
