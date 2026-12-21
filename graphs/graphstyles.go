package graphs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// graphPalette is the diagram's drawing vocabulary, derived from live tokens.
//
// Only Surface and the node-container chrome are the widget's own paintable
// surfaces, and those are style FIELDS on Graph. Everything here is diagram
// ENCODING — what distinguishes an edge from a port handle from a selection
// ring — and it stays a derivation rather than becoming a dozen per-instance
// fields: the granularity a host wants for a diagram is the theme's, and a
// per-node override of "arrowhead colour" would just let a diagram contradict
// itself. Editing the tokens still moves all of it.
type graphPalette struct {
	Grid      color.RGBA
	Edge      color.RGBA
	EdgeWidth int
	Arrowhead color.RGBA
	EdgeLabel color.RGBA
	// Selection is the persistent-selection ring. It reads the derive-once
	// slot (see selectionRingColor), never the raw Primary seed.
	Selection     color.RGBA
	PortHandle    color.RGBA
	PortHandleHot color.RGBA
	RubberBand    color.RGBA
	RubberBorder  color.RGBA
	EdgePreview   color.RGBA
}

// graphPaletteFor reproduces what the GraphStyles table carried.
func graphPaletteFor(t theme.Tokens) graphPalette {
	return graphPalette{
		Grid:          render.WithAlpha(t.OutlineVariant, 0x40),
		Edge:          render.WithAlpha(t.OnSurfaceVariant, 0x99),
		EdgeWidth:     1,
		Arrowhead:     t.OnSurfaceVariant,
		EdgeLabel:     t.OnSurfaceVariant,
		Selection:     selectionRingColor(),
		PortHandle:    t.OutlineVariant,
		PortHandleHot: t.Primary,
		RubberBand:    render.WithAlpha(t.Primary, 0x30),
		RubberBorder:  t.Primary,
		EdgePreview:   render.WithAlpha(t.Primary, 0x80),
	}
}

// selectionRingColor is the persistent-selection ring colour: the theme
// builder's once-derived Selected state colour (Theme.PrimaryStates,
// computed from the Primary seed in themes/build.go), NOT the raw Primary
// token. Read this slot instead of re-deriving — the host edits only
// the seed, and every selected surface then agrees. Falls back to Primary
// on an unbuilt theme (the lazily-created empty Active in headless tests),
// mirroring the historical default.
func selectionRingColor() color.RGBA {
	if s := theme.Active().PrimaryStates.Selected; s.A != 0 {
		return s
	}
	return theme.Active().Tokens.Primary
}

// graphSurfaceFill is the canvas the diagram is laid out on.
func graphSurfaceFill(t theme.Tokens) color.RGBA { return t.SurfaceDim }

// graphContainerChrome is the frame around a container node: a translucent
// surface so nested nodes stay readable through it, with a hairline outline.
func graphContainerChrome(t theme.Tokens) *render.Style {
	fill, border := render.WithAlpha(t.Surface, 0xc0), t.Outline
	return &render.Style{
		BackgroundColor: &fill,
		BorderColor:     &border,
		BorderWidth:     uiInt(1),
		BorderRadius:    uiInt(theme.RadiusMd),
	}
}

// surfaceChrome is the diagram canvas with the widget's own Fill overlaid,
// rebuilt only when the resolved colour changes so ResolveStyle's pointer-keyed
// cache keeps holding.
func (g *Graph) surfaceChrome() *render.Style {
	col := g.Fill.Or(graphSurfaceFill(theme.Active().Tokens))
	if g.surfaceStyle == nil || g.surfaceStyleKey != col {
		c := col
		g.surfaceStyle = &render.Style{BackgroundColor: &c}
		g.surfaceStyleKey = col
	}
	return g.surfaceStyle
}

// effFill reports the canvas colour the property panel should show: the override
// when set, else the derived default recovered to its theme token.
func (g *Graph) effFill() theme.ColorValue {
	if !g.Fill.IsZero() {
		return g.Fill
	}
	return theme.ColorValueForColor(graphSurfaceFill(theme.Active().Tokens))
}
