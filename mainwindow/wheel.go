package mainwindow

import "github.com/ricochet2200/glimmer/theme"

// A WheelEvent's DX and DY count wheel notches, and a scrolling widget moves
// theme.ScrollStepUnits grid units for one. On the desktop Ebiten reports
// notches; a browser reports the distance to scroll, so ebitenWheel turns that
// into the notches that scroll as far (wheel_js.go, wheel_other.go).

// notchesFor returns the wheel notches that scroll dip device-independent
// pixels. A host that lays out in physical pixels, or zooms, has grown its
// grid unit by that much, so the distance grows with it and it is the unscaled
// grid unit that counts here.
func notchesFor(dip float64) float64 {
	return dip / float64(theme.Tokens{}.Space(theme.ScrollStepUnits))
}
