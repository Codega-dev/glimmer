//go:build js

package mainwindow

import "github.com/hajimehoshi/ebiten/v2"

// ebitenWheel reads how far the browser asked to scroll, in notches. ebiten.Wheel
// is no use here: it is the event's bare deltaX and deltaY, which are pixels,
// lines or pages by its deltaMode. ScrollDelta has made pixels of all three.
func ebitenWheel() (dx, dy float64) {
	x, y := ebiten.ScrollDelta()
	return notchesFor(x), notchesFor(y)
}
