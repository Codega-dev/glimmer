// The rounded-rectangle split: a large rounded rectangle drawn as plain
// rectangles plus four small corner paths.
//
// ebiten sizes an anti-aliased path's stencil region from the path's bounding
// box, so one window-sized rounded-rectangle path reserves a window-sized
// stencil region (tens of megabytes that never shrink). Every part this file
// draws has a small bounding box instead: three plain rectangles (which use
// no stencil at all) plus one small path per rounded corner. The union paints
// what DrawRoundedFilled / DrawRoundedFilledCornersAA / DrawRoundedFrame
// paint, to within anti-aliasing on the corner arcs.
//
// No piece overlaps another. That matters because the colours are
// straight-alpha translucent as often as opaque: an overlap would
// double-blend, painting the shared pixels twice as opaque.
package canvas

import (
	"image"
	"image/color"
)

// roundedSplitKappa is the cubic quarter-arc constant RoundedRect uses.
const roundedSplitKappa = 0.5522847498

// FillRoundedRectParts fills r with per-corner radii (top-left, top-right,
// bottom-right, bottom-left) as three plain FillRect rectangles plus one
// small closed path per rounded corner, each filled once with no overlaps
// (see the package comment for why). It reports whether it drew: it declines
// (returns false, draws nothing) when n, the largest radius, is <= 0, when
// any radius is negative, or when 2*n exceeds the width or the height — the
// corner boxes would overlap, so the caller should draw one path instead.
func FillRoundedRectParts(s Surface, r image.Rectangle, radii [4]int, c color.Color) bool {
	n := radii[0]
	for _, v := range radii[1:] {
		if v > n {
			n = v
		}
	}
	if n <= 0 {
		return false
	}
	for _, v := range radii {
		if v < 0 {
			return false
		}
	}
	if 2*n > r.Dx() || 2*n > r.Dy() {
		return false
	}
	// The full-width middle band and the top and bottom strips between the
	// corner boxes. A zero-size band (2*n == width or height) is a FillRect
	// no-op, which keeps the geometry uniform at the boundary.
	s.FillRect(image.Rect(r.Min.X, r.Min.Y+n, r.Max.X, r.Max.Y-n), c)
	s.FillRect(image.Rect(r.Min.X+n, r.Min.Y, r.Max.X-n, r.Min.Y+n), c)
	s.FillRect(image.Rect(r.Min.X+n, r.Max.Y-n, r.Max.X-n, r.Max.Y), c)
	// Each corner's n x n box: squared corners fill plainly, rounded corners
	// fill one small path each. Neither touches the three bands above except
	// along shared edges, so translucent colours blend once.
	corners := [4]struct {
		cx, cy int
		sx, sy int
		rr     int
	}{
		{r.Min.X, r.Min.Y, 1, 1, radii[0]},
		{r.Max.X, r.Min.Y, -1, 1, radii[1]},
		{r.Max.X, r.Max.Y, -1, -1, radii[2]},
		{r.Min.X, r.Max.Y, 1, -1, radii[3]},
	}
	for _, cn := range corners {
		if cn.rr == 0 {
			s.FillRect(image.Rect(
				min(cn.cx, cn.cx+cn.sx*n), min(cn.cy, cn.cy+cn.sy*n),
				max(cn.cx, cn.cx+cn.sx*n), max(cn.cy, cn.cy+cn.sy*n),
			), c)
			continue
		}
		fillCornerPath(s, cn.cx, cn.cy, cn.sx, cn.sy, cn.rr, n, c)
	}
	return true
}

// fillCornerPath fills one rounded corner of the split: the n x n box at the
// corner point (cx, cy) reaching (sx, sy) into the rectangle, minus the
// rounded cut-out of radius rr. k is the RoundedRect quarter-arc constant
// times rr, so the arc is the same cubic the single-path helpers draw.
func fillCornerPath(s Surface, cx, cy, sx, sy, rr, n int, c color.Color) {
	rrf := float64(rr)
	k := rrf * roundedSplitKappa
	nf := float64(n)
	fx := func(d float64) float32 { return float32(float64(cx) + float64(sx)*d) }
	fy := func(d float64) float32 { return float32(float64(cy) + float64(sy)*d) }
	var p Path
	p.MoveTo(fx(rrf), fy(0))
	if n > rr {
		p.LineTo(fx(nf), fy(0))
	}
	p.LineTo(fx(nf), fy(nf))
	p.LineTo(fx(0), fy(nf))
	if n > rr {
		p.LineTo(fx(0), fy(rrf))
	}
	p.CubeTo(fx(0), fy(rrf-k), fx(rrf-k), fy(0), fx(rrf), fy(0))
	p.Close()
	s.Fill(&p, c)
}

// StrokeRoundedFrameParts strokes the width-wide border ring lying just
// inside r — what DrawRoundedFrame paints — as four plain FillRect straight
// runs plus one small open path per corner, each stroked once with no
// overlaps (see the package comment for why). box is the corner extent,
// max(radius, width); run, the corner box side, is box+width. It declines
// (returns false, draws nothing) for a degenerate target (empty r or
// width <= 0, where the helper draws nothing either) or when 2*run exceeds
// the width or the height — the corner boxes would overlap, so the caller
// should stroke one path instead.
func StrokeRoundedFrameParts(s Surface, r image.Rectangle, radius, width int, c color.Color) bool {
	if r.Dx() <= 0 || r.Dy() <= 0 || width <= 0 {
		return false
	}
	box := radius
	if width > box {
		box = width
	}
	run := box + width
	if 2*run > r.Dx() || 2*run > r.Dy() {
		return false
	}
	// The four straight runs, each width thick, between the corner boxes.
	s.FillRect(image.Rect(r.Min.X+run, r.Min.Y, r.Max.X-run, r.Min.Y+width), c)
	s.FillRect(image.Rect(r.Min.X+run, r.Max.Y-width, r.Max.X-run, r.Max.Y), c)
	s.FillRect(image.Rect(r.Min.X, r.Min.Y+run, r.Min.X+width, r.Max.Y-run), c)
	s.FillRect(image.Rect(r.Max.X-width, r.Min.Y+run, r.Max.X, r.Max.Y-run), c)
	corners := [4]struct {
		cx, cy int
		sx, sy int
	}{
		{r.Min.X, r.Min.Y, 1, 1},
		{r.Max.X, r.Min.Y, -1, 1},
		{r.Max.X, r.Max.Y, -1, -1},
		{r.Min.X, r.Max.Y, 1, -1},
	}
	for _, cn := range corners {
		strokeFrameCorner(s, cn.cx, cn.cy, cn.sx, cn.sy, radius, width, run, c)
	}
	return true
}

// strokeFrameCorner strokes the frame's arc of the given radius inside the
// run x run box at the corner point (cx, cy) reaching (sx, sy) into the
// rectangle.
func strokeFrameCorner(s Surface, cx, cy, sx, sy, radius, width, run int, c color.Color) {
	half := float64(width) / 2
	prad := max(0, float64(radius)-half)
	k := prad * roundedSplitKappa
	runf := float64(run)
	fx := func(d float64) float32 { return float32(float64(cx) + float64(sx)*d) }
	fy := func(d float64) float32 { return float32(float64(cy) + float64(sy)*d) }
	var p Path
	p.MoveTo(fx(half), fy(runf))
	p.LineTo(fx(half), fy(half+prad))
	if prad > 0 {
		p.CubeTo(fx(half), fy(half+prad-k), fx(half+prad-k), fy(half), fx(half+prad), fy(half))
	}
	p.LineTo(fx(runf), fy(half))
	// The path runs past the corner box on purpose: the stroke's round
	// caps then fall outside the sub-surface's clip, so they never paint
	// over the straight runs (which would double-blend a translucent
	// colour). What stays inside the clip meets the runs edge to edge.
	s.SubSurface(cornerBox(cx, cy, sx, sy, run, run)).Stroke(&p, float64(width), c)
}

// cornerBox is the w x h box at the corner point (cx, cy) reaching (sx, sy)
// into the rectangle.
func cornerBox(cx, cy, sx, sy, w, h int) image.Rectangle {
	return image.Rect(cx, cy, cx+sx*w, cy+sy*h)
}

// strokeRoundedFrameCornerParts is StrokeRoundedFrameParts with per-corner
// radii (top-left, top-right, bottom-right, bottom-left). A squared corner is
// two plain rectangles, so it stays sharp. It declines (returns false, draws
// nothing) when the corner boxes would overlap.
func strokeRoundedFrameCornerParts(s Surface, r image.Rectangle, radii [4]int, width int, c color.Color) bool {
	run := max(width, radii[0], radii[1], radii[2], radii[3]) + width
	if 2*run > r.Dx() || 2*run > r.Dy() {
		return false
	}
	s.FillRect(image.Rect(r.Min.X+run, r.Min.Y, r.Max.X-run, r.Min.Y+width), c)
	s.FillRect(image.Rect(r.Min.X+run, r.Max.Y-width, r.Max.X-run, r.Max.Y), c)
	s.FillRect(image.Rect(r.Min.X, r.Min.Y+run, r.Min.X+width, r.Max.Y-run), c)
	s.FillRect(image.Rect(r.Max.X-width, r.Min.Y+run, r.Max.X, r.Max.Y-run), c)
	corners := [4]struct {
		cx, cy int
		sx, sy int
	}{
		{r.Min.X, r.Min.Y, 1, 1},
		{r.Max.X, r.Min.Y, -1, 1},
		{r.Max.X, r.Max.Y, -1, -1},
		{r.Min.X, r.Max.Y, 1, -1},
	}
	for i, cn := range corners {
		if radii[i] > 0 {
			strokeFrameCorner(s, cn.cx, cn.cy, cn.sx, cn.sy, radii[i], width, run, c)
			continue
		}
		s.FillRect(cornerBox(cn.cx, cn.cy, cn.sx, cn.sy, run, width), c)
		s.FillRect(cornerBox(cn.cx, cn.cy+cn.sy*width, cn.sx, cn.sy, width, run-width), c)
	}
	return true
}
