package canvas

import "image/color"

// Dot is one filled circle of a DrawDots batch: its centre and radius in the
// target surface's pixels, and a straight-alpha colour.
type Dot struct {
	X, Y, R float32
	Color   color.RGBA
}

// DotSurface is a Surface that paints many filled circles in one draw. A
// plot of tens of thousands of points is out of reach when each point is a
// path of its own: on the GPU every anti-aliased path passes through the
// stencil buffer. DrawDots hands its batch to a surface that implements this
// interface and fills one circle path per dot otherwise.
//
// **invariant:** FillDots paints what one DrawFilledCircle per dot paints, in
// slice order, to within anti-aliasing on the edges: a later dot covers an
// earlier one, and a dot with no radius paints nothing.
type DotSurface interface {
	Surface
	FillDots(dots []Dot)
}

// DrawDots fills every dot, in order. The slice is read, never kept.
func DrawDots(s Surface, dots []Dot) {
	if ds, ok := s.(DotSurface); ok {
		ds.FillDots(dots)
		return
	}
	for _, d := range dots {
		if d.R > 0 && d.Color.A > 0 {
			DrawFilledCircle(s, float64(d.X), float64(d.Y), float64(d.R), d.Color)
		}
	}
}
