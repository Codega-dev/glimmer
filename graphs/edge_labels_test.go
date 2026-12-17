package graphs

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestEdgeLabelsVisible pins the hover-only contract: default draws
// everything; opted in, only the hovered edge keeps its text.
func TestEdgeLabelsVisible(t *testing.T) {
	g := NewGraph("g")
	if !g.edgeLabelsVisible(false) || !g.edgeLabelsVisible(true) {
		t.Error("default graph should draw all edge labels")
	}
	g.EdgeLabelsOnHover = true
	if g.edgeLabelsVisible(false) {
		t.Error("hover-only graph should hide non-hovered edge labels")
	}
	if !g.edgeLabelsVisible(true) {
		t.Error("hover-only graph should draw the hovered edge label")
	}
}

// labelInk draws s with drawEdgeMidLabel on a horizontal route and returns the
// vertical extent of the inked pixels.
func labelInk(t *testing.T, s string, placement EdgeLabelPlacement, col color.RGBA) (top, bottom int, surf *canvas.CPUSurface) {
	t.Helper()
	surf = canvas.NewCPUSurface(300, 200)
	pts := []pointF{{X: 20, Y: 100}, {X: 280, Y: 100}}
	drawEdgeMidLabel(surf, pts, s, placement, col, color.RGBA{})
	top, bottom = math.MaxInt, -1
	img := surf.Image()
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			if img.RGBAAt(x, y).A != 0 {
				top, bottom = min(top, y), max(bottom, y)
			}
		}
	}
	return top, bottom, surf
}

// TestEdgeLabel_MultiLine: lines split on "\n", each on its own row, and the
// block grows upward so its last line sits where a one-line label always did.
func TestEdgeLabel_MultiLine(t *testing.T) {
	ink := color.RGBA{A: 255}
	oneTop, oneBottom, _ := labelInk(t, "HH", LabelAbove, ink)
	threeTop, threeBottom, _ := labelInk(t, "HH\nHH\nHH", LabelAbove, ink)
	lh := render.UILineHeightAtScale(1)
	if threeBottom != oneBottom {
		t.Errorf("last line moved: bottom %d, one-line label bottom %d", threeBottom, oneBottom)
	}
	if got, want := oneTop-threeTop, 2*lh; got != want {
		t.Errorf("block grew %d px upward, want two line heights = %d", got, want)
	}
	// Each line is centred on its own width.
	_, _, surf := labelInk(t, "H\nHHHHHH", LabelAbove, ink)
	left := func(y0, y1 int) int {
		for x := 0; x < 300; x++ {
			for y := y0; y <= y1; y++ {
				if surf.Image().RGBAAt(x, y).A != 0 {
					return x
				}
			}
		}
		return -1
	}
	short, long := left(0, 100-4-lh-2+lh/2), left(100-4-lh/2, 100)
	if short <= long {
		t.Errorf("short line starts at x=%d, not right of the long line's x=%d: lines are not centred", short, long)
	}
}

// TestEdgeLabel_OnLineBacking: LabelOnLine centres the block on the route and
// paints a canvas-coloured rectangle over the line behind it, and nothing
// beyond the padding.
func TestEdgeLabel_OnLineBacking(t *testing.T) {
	surf := canvas.NewCPUSurface(300, 200)
	line := color.RGBA{A: 255}
	for x := 0; x < 300; x++ {
		surf.Image().SetRGBA(x, 100, line)
	}
	backing := color.RGBA{G: 200, A: 255}
	pts := []pointF{{X: 20, Y: 100}, {X: 280, Y: 100}}
	drawEdgeMidLabel(surf, pts, "Label", LabelOnLine, color.RGBA{R: 255, G: 255, B: 255, A: 255}, backing)

	w := render.MeasureUITextWidth("Label")
	left := 150 - w/2
	img := surf.Image()
	if got := img.RGBAAt(left-labelBackingPad+1, 100); got != backing {
		t.Errorf("line just inside the backing = %v, want the backing colour", got)
	}
	if got := img.RGBAAt(left-labelBackingPad-3, 100); got != line {
		t.Errorf("line outside the backing = %v, want it untouched", got)
	}
	// Centred vertically: backing rows straddle the route.
	if img.RGBAAt(left, 100-render.UILineHeightAtScale(1)/2+1) == (color.RGBA{}) {
		t.Error("backing does not reach above the route")
	}
	// LabelAbove draws no backing.
	above := canvas.NewCPUSurface(300, 200)
	drawEdgeMidLabel(above, pts, "Label", LabelAbove, color.RGBA{A: 255}, backing)
	for y := 0; y < 200; y++ {
		for x := 0; x < 300; x++ {
			if above.Image().RGBAAt(x, y) == backing {
				t.Fatalf("LabelAbove painted a backing pixel at (%d,%d)", x, y)
			}
		}
	}
}

// TestEdgeLabel_Color: LabelColor (a theme.ColorValue, token or literal)
// recolours the edge's text; unset keeps the theme's edge-label colour.
func TestEdgeLabel_Color(t *testing.T) {
	magenta := color.RGBA{R: 255, B: 255, A: 255}
	count := func(lc theme.ColorValue, want color.RGBA) int {
		g := NewGraph("g")
		for _, n := range []*GraphNode{
			{NodeID: "A", X: 0, Y: 0, W: 80, H: 40}, {NodeID: "B", X: 300, Y: 0, W: 80, H: 40},
		} {
			if err := g.AddNode(n); err != nil {
				t.Fatal(err)
			}
		}
		if err := g.AddEdge(&GraphEdge{FromID: "A", ToID: "B", Label: "text", SourceLabel: "1", LabelColor: lc}); err != nil {
			t.Fatal(err)
		}
		g.Layout(render.Rect{W: 500, H: 200})
		surf := canvas.NewCPUSurface(500, 200)
		g.Draw(surf)
		n := 0
		for y := 0; y < 200; y++ {
			for x := 0; x < 500; x++ {
				if surf.Image().RGBAAt(x, y) == want {
					n++
				}
			}
		}
		return n
	}
	if n := count(theme.ColorValue{}, magenta); n != 0 {
		t.Errorf("unset LabelColor drew %d magenta pixels", n)
	}
	if n := count(theme.LiteralColor(magenta), magenta); n == 0 {
		t.Error("literal LabelColor drew no text in its colour")
	}
	errCol := theme.Active().Tokens.Error
	if n := count(theme.TokenColor(theme.ColorError), errCol); n == 0 {
		t.Error("token LabelColor drew no text in the token's colour")
	}
}
