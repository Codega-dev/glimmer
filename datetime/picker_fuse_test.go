package datetime

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDatePickerStatic_FusesCalendarCorners covers the shell↔calendar corner
// coordination: on Layout the shell squares the calendar's top edge (to butt
// the toolbar) and rounds its bottom to the composite's Soft radius, so the
// toolbar + calendar read as one card. The toolbar mirrors this by rounding
// only its top (verified visually in datepicker-static.png).
func TestDatePickerStatic_FusesCalendarCorners(t *testing.T) {
	dp := NewDatePickerStatic("dp")
	const w, h = 320, 420
	dp.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})

	if !dp.cal.hosted {
		t.Fatal("calendar should be hosted after Layout in the shell")
	}
	if dp.cal.hostTopR != 0 {
		t.Errorf("hosted top radius: want 0 (squared against toolbar), got %d", dp.cal.hostTopR)
	}
	want := theme.ShapeRadius(render.Soft, w, h)
	if want <= 0 {
		t.Fatalf("test precondition: composite Soft radius should be > 0, got %d", want)
	}
	if dp.cal.hostBotR != want {
		t.Errorf("hosted bottom radius: want %d (composite Soft), got %d", want, dp.cal.hostBotR)
	}
}
