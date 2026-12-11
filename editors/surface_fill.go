package editors

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// fillRect fills an axis-aligned rectangle described by a float top-left plus
// size. It is the render-Surface translation of the ebitenutil.DrawRect calls
// the editor grew before the drawing target became canvas.Surface; keeping the
// float signature lets those call sites stay byte-identical.
func fillRect(s canvas.Surface, x, y, w, h float64, c color.Color) {
	s.FillRect(image.Rect(int(x), int(y), int(x+w), int(y+h)), c)
}
