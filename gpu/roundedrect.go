package gpu

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
)

// roundedSplitMinArea is the rectangle area (in pixels) at which a rounded
// rectangle switches from one path to the split: below it the stencil region
// is small and one path is fewer draw calls.
//
// The stencil region follows the path's bounding box, not the sub-image the
// path is drawn through: drawing a window-sized path through four small
// corner sub-surfaces still reserves four window-sized stencil regions. Each
// corner therefore gets its own small path (see canvas.FillRoundedRectParts
// and canvas.StrokeRoundedFrameParts), whose bounds stay corner-sized.
const roundedSplitMinArea = 65536

// FillRoundedRect implements canvas.RoundedRectSurface: large rectangles go
// through the split, smaller ones draw the same path DrawRoundedFilled
// builds. CPUSurface and PDFSurface do not implement the interface — the CPU
// rasteriser has no stencil buffer to save, so it keeps drawing one path.
func (s *EbitenSurface) FillRoundedRect(r image.Rectangle, radius int, c color.Color) {
	if r.Dx() > 0 && r.Dy() > 0 && r.Dx()*r.Dy() >= roundedSplitMinArea {
		if canvas.FillRoundedRectParts(s, r, [4]int{radius, radius, radius, radius}, c) {
			return
		}
	}
	if radius <= 0 {
		s.FillRect(r, c)
		return
	}
	var p canvas.Path
	p.RoundedRect(r, float64(radius))
	s.Fill(&p, c)
}

// FillRoundedRectCorners implements canvas.RoundedRectSurface: large
// rectangles go through the split, smaller ones draw the same path
// DrawRoundedFilledCornersAA builds.
func (s *EbitenSurface) FillRoundedRectCorners(r image.Rectangle, rTL, rTR, rBR, rBL int, c color.Color) {
	if r.Dx() > 0 && r.Dy() > 0 && r.Dx()*r.Dy() >= roundedSplitMinArea {
		if canvas.FillRoundedRectParts(s, r, [4]int{rTL, rTR, rBR, rBL}, c) {
			return
		}
	}
	if rTL <= 0 && rTR <= 0 && rBR <= 0 && rBL <= 0 {
		s.FillRect(r, c)
		return
	}
	var p canvas.Path
	p.RoundedRectCorners(r, rTL, rTR, rBR, rBL)
	s.Fill(&p, c)
}

// StrokeRoundedFrame implements canvas.RoundedRectSurface: large rings go
// through the split, smaller ones stroke the same path DrawRoundedFrame
// strokes.
func (s *EbitenSurface) StrokeRoundedFrame(r image.Rectangle, radius, width int, c color.Color) {
	if r.Dx() > 0 && r.Dy() > 0 && r.Dx()*r.Dy() >= roundedSplitMinArea {
		if canvas.StrokeRoundedFrameParts(s, r, radius, width, c) {
			return
		}
	}
	if width <= 0 {
		return
	}
	half := float64(width) / 2
	rad := float64(radius) - half
	if rad < 0 {
		rad = 0
	}
	var p canvas.Path
	p.RoundedRectF(float64(r.Min.X)+half, float64(r.Min.Y)+half,
		float64(r.Max.X)-half, float64(r.Max.Y)-half, rad)
	s.Stroke(&p, float64(width), c)
}

// Compile-time assertion that EbitenSurface offers the split seam.
var _ canvas.RoundedRectSurface = (*EbitenSurface)(nil)
