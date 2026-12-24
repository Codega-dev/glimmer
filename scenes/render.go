package scenes

import (
	"image"
	"image/color"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// pinnedNow is the clock every scene renders under: the shots'
// fixedReference day (cmd/widget-shots/datetimeshots), at noon UTC so the
// date is the same in every time zone from UTC-11 to UTC+11.
var pinnedNow = time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)

// pinnedZone is the local time zone every scene renders in. A chart's time
// axis labels its ticks in time.Local, so without it the same scene draws
// other labels on a machine in another zone (a CI runner is in UTC).
var pinnedZone = time.FixedZone("scenes", -4*60*60)

// pinTime sets the clock to pinnedNow and time.Local to pinnedZone, and
// returns the function that restores both.
func pinTime() (restore func()) {
	restoreClock := clock.Set(clock.Fixed(pinnedNow))
	prevZone := time.Local
	time.Local = pinnedZone
	return func() {
		time.Local = prevZone
		restoreClock()
	}
}

// Render draws a scene onto a fresh CPU surface at an 8px inset and returns
// the pixels. It is the single draw path for a scene: the shot harness and
// every test that wants to know what a scene looks like call this, so a
// scene renders the same bytes everywhere.
//
// **invariant:** Render pins clock to pinnedNow and time.Local to
// pinnedZone for the call: two calls with the same scene and theme produce
// byte-identical pixels on any day, in any time zone. The caller picks the theme with theme.SetTheme before calling.
func Render(s Scene) *image.RGBA {
	defer pinTime()()
	surf := canvas.NewCPUSurface(s.W, s.H)
	bg := theme.Active().Tokens.SurfaceDim
	if bg.A == 0 {
		bg = color.RGBA{R: 0xfe, G: 0xfb, B: 0xff, A: 0xff}
	}
	surf.FillRect(image.Rect(0, 0, s.W, s.H), bg)

	w := Place(s)
	w.Draw(surf)
	// Widgets that paint above the main tree (dropdowns, menus) implement
	// overlay.Overlay; without a dispatcher around we invoke the overlay path
	// directly so open-state scenes include the dropdown paper.
	if ov, ok := w.(overlay.Overlay); ok {
		ov.DrawOverlay(surf)
	}
	return surf.Image()
}

// Place builds a scene and lays it out exactly as Render does: measured at the
// canvas minus an 8px inset, capped to it, and centred (or pinned to the top
// inset for a Top scene). Render and the clipped-content audit both call it so
// they can never drift.
//
// **invariant:** Place is the one measure-and-place path for a scene.
// Place pins the clock and time zone as Render does; the pin is
// process-wide for the call, so construction and layout read the pinned time
// and the caller's is restored on return.
func Place(s Scene) core.Widget {
	defer pinTime()()
	w := s.Make()
	inset := 8
	natural := w.Measure(render.Constraints{MaxW: s.W - inset*2, MaxH: s.H - inset*2})
	rw, rh := natural.W, natural.H
	if rw > s.W-inset*2 {
		rw = s.W - inset*2
	}
	if rh > s.H-inset*2 {
		rh = s.H - inset*2
	}
	rx := (s.W - rw) / 2
	ry := (s.H - rh) / 2
	if s.Top {
		ry = inset
	}
	w.Layout(render.Rect{X: rx, Y: ry, W: rw, H: rh})
	return w
}

// TouchedEdges reports which sides of the canvas the subject reaches: the
// letters of the sides (T, B, L, R, in that order) on which any pixel of the
// outermost one-pixel ring differs from bg. It returns "" when the subject
// stays off the edge. Tests use it to catch a canvas that crops its subject;
// the page fill is flat so the comparison is exact.
func TouchedEdges(img *image.RGBA, bg color.RGBA) string {
	b := img.Bounds()
	if b.Empty() {
		return ""
	}
	minX, minY := b.Min.X, b.Min.Y
	maxX, maxY := b.Max.X-1, b.Max.Y-1
	out := ""
	touched := func(x, y int) bool { return img.RGBAAt(x, y) != bg }
	top, bottom, left, right := false, false, false, false
	for x := minX; x <= maxX; x++ {
		if !top && touched(x, minY) {
			top = true
		}
		if !bottom && touched(x, maxY) {
			bottom = true
		}
		if top && bottom {
			break
		}
	}
	for y := minY; y <= maxY; y++ {
		if !left && touched(minX, y) {
			left = true
		}
		if !right && touched(maxX, y) {
			right = true
		}
		if left && right {
			break
		}
	}
	if top {
		out += "T"
	}
	if bottom {
		out += "B"
	}
	if left {
		out += "L"
	}
	if right {
		out += "R"
	}
	return out
}
