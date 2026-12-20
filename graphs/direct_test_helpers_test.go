package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// shapedFake is a node widget with named row anchors and, optionally, a
// diamond outline, so the direct-edge tests can pin both interfaces.
type shapedFake struct {
	*testutil.FakeLeaf
	anchors map[string]int
	diamond bool
}

func (s *shapedFake) AnchorY(id string) (int, bool) {
	y, ok := s.anchors[id]
	return y, ok
}

// Outline reports a diamond inscribed in b when the fake is shaped. Only
// diamonds register as Outliner through shapedNode; see below.
func (s *shapedFake) Outline(b render.Rect) [][2]float64 {
	cx, cy := float64(b.X)+float64(b.W)/2, float64(b.Y)+float64(b.H)/2
	return [][2]float64{
		{cx, float64(b.Y)}, {float64(b.Right()), cy},
		{cx, float64(b.Bottom())}, {float64(b.X), cy},
	}
}

// plainFake has anchors but no outline.
type plainFake struct {
	*testutil.FakeLeaf
	anchors map[string]int
}

func (p *plainFake) AnchorY(id string) (int, bool) {
	y, ok := p.anchors[id]
	return y, ok
}

// directNode adds a node with the given anchors; diamond makes its widget an
// Outliner.
func directNode(g *Graph, id string, x, y, w, h int, anchors map[string]int, diamond bool) {
	_ = g.AddNode(&GraphNode{NodeID: id, X: x, Y: y, W: w, H: h})
	if diamond {
		g.SetNodeWidget(id, &shapedFake{FakeLeaf: testutil.NewFakeLeaf(id, w, h), anchors: anchors, diamond: true})
		return
	}
	g.SetNodeWidget(id, &plainFake{FakeLeaf: testutil.NewFakeLeaf(id, w, h), anchors: anchors})
}

// laidOut lays g out in a 600x400 box so frames exist.
func laidOut(g *Graph) {
	g.SetBounds(render.Rect{W: 600, H: 400})
	g.Layout(g.Bounds())
}

// drawnEdges renders only g's edges onto a fresh CPU surface.
func drawnEdges(t *testing.T, g *Graph) *canvas.CPUSurface {
	t.Helper()
	laidOut(g)
	surf := canvas.NewCPUSurface(600, 400)
	g.drawEdges(surf)
	return surf
}

// inkAt reports whether any pixel in the (inclusive) box has ink.
func inkAt(surf *canvas.CPUSurface, x0, y0, x1, y1 int) bool {
	img := surf.Image()
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if img.RGBAAt(x, y).A != 0 {
				return true
			}
		}
	}
	return false
}

// routeOf returns e's cached world route after a rebuild.
func routeOf(t *testing.T, g *Graph, edgeID string) []pointF {
	t.Helper()
	laidOut(g)
	g.invalidateRoutes()
	r := g.avoidEdgeRoutes()[edgeID]
	if len(r) < 2 {
		t.Fatalf("edge %s has no route: %v", edgeID, r)
	}
	return r
}

// pointRender is a render.Point literal for test brevity.
func pointRender(x, y int) render.Point { return render.Point{X: x, Y: y} }
