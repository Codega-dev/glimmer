package slides

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// Geometry of a quote on a slide and its tint. The canvas units are the slide's
// own, which no theme scales.
const (
	quoteSideUnits = 28
	quoteTopUnits  = 20
	quoteBar       = 2
	quoteTint      = 0.05
)

// quoteChrome is a blockquote on a slide: a pull quote between two bars in the
// accent.
//
// **invariant:** both colours are the look's.
type quoteChrome struct {
	bar, fill color.RGBA
	round     int
}

func (quoteChrome) Kind() string { return "slide_quote" }

func (quoteChrome) Inset() render.Box {
	x, y := units(quoteSideUnits), units(quoteTopUnits+quoteBar)
	return render.Box{Left: x, Right: x, Top: y, Bottom: y}
}

func (q quoteChrome) Paint(s canvas.Surface, r render.Rect) {
	h := units(quoteBar)
	render.DrawRoundedFilled(s, r, q.round, q.fill)
	render.DrawFilledRects(s, []render.Rect{{X: r.X, Y: r.Y, W: r.W, H: h}, {X: r.X, Y: r.Bottom() - h, W: r.W, H: h}}, q.bar)
}
