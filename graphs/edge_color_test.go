package graphs

import (
	"image/color"
	"testing"
)

// The heads of an edge with a colour of its own are drawn in that colour, on
// every kind of head and on the stub of an edge whose far node is hidden; an
// edge with none keeps the theme's arrowhead tone.
func TestEdgeColor_ColoursTheHeads(t *testing.T) {
	ink, own := color.RGBA{A: 255}, color.RGBA{R: 200, A: 255}
	inkTheme(t, ink)
	draw := func(kind EdgeMarker, c *color.RGBA) (red, dark int) {
		g := nestedGraph(leaf("a"), leaf("b"))
		_ = g.AddEdge(&GraphEdge{EdgeID: "ab", FromID: "a", ToID: "b", Style: EdgeOrthogonal, SourceMarker: kind, TargetMarker: kind, Color: c})
		g.AutoArrangeNested(NestedArrange{})
		surf := drawGroup(g)
		pts := g.routeScreenPts(g.edges[0], g.avoidEdgeRoutes())
		for _, box := range headRects(routeItem{edge: g.edges[0], pts: pts}, 1) {
			for y := box.Y; y < box.Bottom(); y++ {
				for x := box.X; x < box.Right(); x++ {
					// A thin stroke is blended with the ground, so a pixel is
					// told by its hue: the theme's ink greys it, the edge's
					// own reddens it.
					switch c := surf.Image().RGBAAt(x, y); {
					case int(c.R) > int(c.G)+40:
						red++
					case c.R < 160:
						dark++
					}
				}
			}
		}
		return red, dark
	}
	for _, kind := range []EdgeMarker{MarkerArrow, MarkerOpenArrow, MarkerFilledDiamond, MarkerCross, MarkerOneOrMore} {
		if red, dark := draw(kind, &own); red == 0 || dark > 0 {
			t.Errorf("marker %v of a coloured edge: %d pixels in its colour, %d in the theme's", kind, red, dark)
		}
	}
	if red, _ := draw(MarkerArrow, nil); red > 0 {
		t.Errorf("an edge with no colour has %d pixels of one", red)
	}
}

// edgeInks is what the ghost stub and the line itself read.
func TestEdgeInks(t *testing.T) {
	line, arrow, own := color.RGBA{R: 1, A: 255}, color.RGBA{R: 2, A: 255}, color.RGBA{R: 3, A: 255}
	if l, a := edgeInks(&GraphEdge{}, line, arrow); l != line || a != arrow {
		t.Errorf("unset: %v %v", l, a)
	}
	if l, a := edgeInks(&GraphEdge{Color: &own}, line, arrow); l != own || a != own {
		t.Errorf("set: %v %v", l, a)
	}
}
