package graphs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

type graphSurfaceCounter struct {
	newLayers int
	clears    int
	fills     int
	blits     int
}

// countingGraphSurface wraps CPU pixels and counts layer allocations, clears,
// fills and blits on the root and every layer it creates.
type countingGraphSurface struct {
	*canvas.CPUSurface
	c *graphSurfaceCounter
}

func newCountingGraphSurface(w, h int) *countingGraphSurface {
	return &countingGraphSurface{
		CPUSurface: canvas.NewCPUSurface(w, h),
		c:          &graphSurfaceCounter{},
	}
}

func (s *countingGraphSurface) NewLayer(w, h int) canvas.Surface {
	s.c.newLayers++
	return &countingGraphSurface{CPUSurface: canvas.NewCPUSurface(w, h), c: s.c}
}

func (s *countingGraphSurface) OwnsLayer(src canvas.Surface) bool {
	_, ok := src.(*countingGraphSurface)
	return ok
}

func (s *countingGraphSurface) Clear() {
	s.c.clears++
	s.CPUSurface.Clear()
}

func (s *countingGraphSurface) FillRect(r image.Rectangle, col color.Color) {
	s.c.fills++
	s.CPUSurface.FillRect(r, col)
}

func (s *countingGraphSurface) Fill(p *canvas.Path, col color.Color) {
	s.c.fills++
	s.CPUSurface.Fill(p, col)
}

func (s *countingGraphSurface) Stroke(p *canvas.Path, width float64, col color.Color) {
	s.c.fills++
	s.CPUSurface.Stroke(p, width, col)
}

func (s *countingGraphSurface) unwrap(src canvas.Surface) canvas.Surface {
	if l, ok := src.(*countingGraphSurface); ok {
		return l.CPUSurface
	}
	return src
}

func (s *countingGraphSurface) DrawSurface(src canvas.Surface, at image.Point) {
	s.c.blits++
	s.CPUSurface.DrawSurface(s.unwrap(src), at)
}

func (s *countingGraphSurface) DrawSurfaceAlpha(src canvas.Surface, at image.Point, alpha float64) {
	s.c.blits++
	s.CPUSurface.DrawSurfaceAlpha(s.unwrap(src), at, alpha)
}

func (s *countingGraphSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	s.c.blits++
	s.CPUSurface.DrawSurfaceClipped(s.unwrap(src), at, clip)
}

func (s *countingGraphSurface) DrawSurfaceScaled(src canvas.Surface, dst image.Rectangle) {
	s.c.blits++
	s.CPUSurface.DrawSurfaceScaled(s.unwrap(src), dst)
}

// TestGraphReusesLayerWhenUnchanged: repeated Draws with nothing changed paint
// the static scene once and reuse the layer; a model change repaints once
// without reallocating the layer; a hover change repaints no static scene.
func TestGraphReusesLayerWhenUnchanged(t *testing.T) {
	g := NewGraph("g")
	if err := g.AddNode(graphMakeNode("a", 20, 20, 80, 40)); err != nil {
		t.Fatal(err)
	}
	if err := g.AddNode(graphMakeNode("b", 220, 20, 80, 40)); err != nil {
		t.Fatal(err)
	}
	if err := g.AddEdge(&GraphEdge{
		EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal, Label: "link",
	}); err != nil {
		t.Fatal(err)
	}
	g.SetBounds(render.Rect{W: 420, H: 300})
	g.Layout(g.Bounds())
	surf := newCountingGraphSurface(420, 300)

	g.Draw(surf)
	if surf.c.newLayers != 1 {
		t.Fatalf("first Draw allocated %d layers, want 1 static layer", surf.c.newLayers)
	}
	if surf.c.clears != 1 {
		t.Fatalf("first Draw cleared %d layers, want 1 paint", surf.c.clears)
	}
	firstFills := surf.c.fills
	if firstFills == 0 {
		t.Fatal("setup: first Draw painted no fills")
	}

	const n = 6
	for i := 0; i < n; i++ {
		g.Draw(surf)
	}
	if surf.c.clears != 1 {
		t.Errorf("%d unchanged Draws repainted the static scene %d times, want 1", n, surf.c.clears)
	}
	if surf.c.fills != firstFills {
		t.Errorf("unchanged Draws painted %d fills after %d, want no repaint", surf.c.fills, firstFills)
	}
	if surf.c.newLayers != 1 {
		t.Errorf("unchanged Draws allocated %d layers, want 1 reused", surf.c.newLayers)
	}

	// Hover is a transient overlay: the cached static scene stays untouched.
	g.hoverNodeID = "a"
	g.Draw(surf)
	if surf.c.clears != 1 {
		t.Errorf("hover change repainted the static scene: clears=%d, want 1", surf.c.clears)
	}
	g.hoverNodeID = ""

	// A model change repaints the scene exactly once and still reuses the layer.
	g.SetNodePosition("b", 240, 80)
	g.Draw(surf)
	if surf.c.clears != 2 {
		t.Errorf("model change clears=%d, want 2 (one repaint)", surf.c.clears)
	}
	if surf.c.fills <= firstFills {
		t.Errorf("model change painted no new scene fills: %d, had %d", surf.c.fills, firstFills)
	}
	if surf.c.newLayers != 1 {
		t.Errorf("model change allocated %d layers, want the 1 reused", surf.c.newLayers)
	}
	afterChange := surf.c.fills
	g.Draw(surf)
	g.Draw(surf)
	if surf.c.clears != 2 || surf.c.fills != afterChange {
		t.Errorf("Draws after model change repainted again: clears=%d fills=%d, want clears=2 fills=%d",
			surf.c.clears, surf.c.fills, afterChange)
	}
}
