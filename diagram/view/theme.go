package view

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// look is what one node paints with, resolved against the active theme.
type look struct {
	fill, stroke, text color.RGBA
	// solid is the tone a shape with no inside draws in (a state's dot, a
	// fork bar): the fill if the style gave one, else the stroke, else the
	// theme's text tone.
	solid        color.RGBA
	strokeW      float64
	dash         []float64
	bold, italic bool
}

// defaultStrokeW is a diagram's hairline at UI scale 1: Mermaid draws node
// outlines 1 px wide, and a literal 1 is the allowed hairline. A look holds it
// at the UI scale it is resolved at.
const defaultStrokeW = 1.0

// resolveLook turns a node's resolved style into colours.
//
// An explicit property in st draws as written, a raw colour (decision 2). Any
// property st leaves unset follows the theme's tokens (decision 2b), so an
// unstyled diagram is light or dark with the page. A custom fill with no
// `color` gets the more readable of the theme's two text tones over it.
//
// **Ensures:** the result is a pure function of (st, tk): resolving twice
// gives equal looks, and a change of theme changes only the unset parts.
func resolveLook(st diagram.Style, tk theme.Tokens) look {
	lk := look{
		fill:    tk.SurfaceHigh,
		stroke:  tk.Outline,
		text:    tk.OnSurface,
		strokeW: ui(defaultStrokeW),
	}
	if st.Fill != nil {
		lk.fill = st.Fill.Resolve(tk)
	}
	if st.Stroke != nil {
		lk.stroke = st.Stroke.Resolve(tk)
	}
	if st.StrokeWidth != nil && *st.StrokeWidth >= 0 {
		lk.strokeW = ui(*st.StrokeWidth)
	}
	lk.dash = uiDash(st.Dash)
	lk.solid = tk.OnSurface
	if st.Stroke != nil {
		lk.solid = lk.stroke
	}
	if st.Fill != nil {
		lk.solid = lk.fill
	}
	switch {
	case st.Color != nil:
		lk.text = st.Color.Resolve(tk)
	case st.Fill != nil:
		lk.text = inkOn(lk.fill, tk)
	}
	lk.bold = isBold(st.FontWeight)
	lk.italic = strings.EqualFold(strings.TrimSpace(st.FontStyle), "italic") ||
		strings.EqualFold(strings.TrimSpace(st.FontStyle), "oblique")
	return lk
}

// inkOn picks the readable text tone over fill: whichever of the theme's
// OnSurface and Surface contrasts more once fill is laid over the page, taken
// toward black or white only as far as it needs to read at the text minimum.
// A translucent fill is judged as it shows, not as written.
func inkOn(fill color.RGBA, tk theme.Tokens) color.RGBA {
	seen := overPage(fill, tk)
	ink := render.BestInk(seen, tk.OnSurface, tk.Surface)
	if render.ContrastRatio(seen, ink) >= render.TextContrastMin {
		return ink
	}
	extreme := render.Darken(ink, 1)
	if render.Luma(ink) >= 0.5 {
		extreme = render.Lighten(ink, 1)
	}
	return render.TowardContrast(ink, extreme, render.TextContrastMin, seen)
}

// overPage composites a possibly translucent colour over the page ground.
func overPage(c color.RGBA, tk theme.Tokens) color.RGBA {
	if c.A == 255 {
		return c
	}
	page := render.Opaque(tk.SurfaceDim)
	return render.Opaque(render.MixRGB(page, render.Opaque(c), float64(c.A)/255))
}

// isBold reads a CSS font-weight: "bold", "bolder", or a number from 600.
func isBold(w string) bool {
	w = strings.ToLower(strings.TrimSpace(w))
	switch w {
	case "":
		return false
	case "bold", "bolder":
		return true
	}
	n := 0
	for _, r := range w {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
	}
	return n >= 600
}

// nodeStyle resolves the style a node draws with, in Mermaid's order: the
// document's `default` class, then each of the node's classes in order, then
// the `clickable` class a node with a link carries (Mermaid adds it when it
// reads the `click`, and the model does not store it), then the node's own
// style. Unknown classes are skipped.
func nodeStyle(d *diagram.Doc, n *diagram.Node) diagram.Style {
	var st diagram.Style
	if d != nil {
		if c := d.Classes["default"]; c != nil {
			st = c.Style.Over(st)
		}
		for _, name := range n.Classes {
			if c := d.Classes[name]; c != nil {
				st = c.Style.Over(st)
			}
		}
	}
	if n.Link != nil && d != nil {
		if c := d.Classes["clickable"]; c != nil {
			st = c.Style.Over(st)
		}
	}
	return n.Style.Over(st)
}
