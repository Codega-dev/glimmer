package render

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// DrawUITextZoomed draws value in the default UI face (the one DrawUIText
// uses) at k times its size, y being the baseline. It is for text that follows
// a zoom the widget owns, such as the labels of a graph's edges. k of 1 is
// DrawUIText exactly.
func DrawUITextZoomed(dst canvas.Surface, value string, x, y int, col color.Color, k float64) {
	if k <= 0 || k == 1 {
		DrawUIText(dst, value, x, y, col)
		return
	}
	drawBundled(dst, value, x, y, col, FamilySans, uiEmPx*k, WeightRegular, false)
}

// MeasureUITextZoomed is the advance of value in the face DrawUITextZoomed
// paints at the same k, so centring and boxes agree with the glyphs.
func MeasureUITextZoomed(value string, k float64) int {
	if k <= 0 || k == 1 {
		return MeasureUITextWidth(value)
	}
	return faceAdvanceWidth(gotextFace(FamilySans, uiEmPx*k, WeightRegular, false), value)
}
