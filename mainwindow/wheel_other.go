//go:build !js

package mainwindow

import "github.com/hajimehoshi/ebiten/v2"

// ebitenWheel reads the wheel, which the desktop reports in notches.
func ebitenWheel() (dx, dy float64) { return ebiten.Wheel() }
