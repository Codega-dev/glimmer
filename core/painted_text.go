package core

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// TextRun is one run of text a widget paints itself.
type TextRun struct {
	Text     string      // the whole text the widget means to show, before any ellipsis it applies
	Box      render.Rect // the rect the run is clipped to, in the same space as Bounds
	NaturalW int         // single-line width Text needs at its text role
	NaturalH int         // single-line height at its text role
	Color    color.RGBA  // resolved text colour
	Fill     color.RGBA  // opaque fill the widget paints directly under the run; zero when the text sits on its parent's background
}

// TextPainter is implemented by a widget that paints text itself rather than through a child Label, so a
// checker can judge that text (fits its box, contrast, drawable runes) without drawing.
//
// **invariant:** PaintedText reads only laid-out state: it returns what the next Draw paints, draws nothing,
// builds no widget, and returns nil for a widget that paints no text or is not laid out.
// **invariant:** a run's Box lies inside the widget's Bounds.
type TextPainter interface{ PaintedText() []TextRun }
