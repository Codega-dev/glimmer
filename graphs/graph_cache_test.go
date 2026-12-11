package graphs

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"
)

// drawCounter is a leaf whose Draw only tallies calls (no ebiten commands), so
// a test can observe how many times the graph frame rasterised its inner
// subtree. Its needsRepaint follows the normal BaseWidget lifecycle.
type drawCounter struct {
	*core.BaseWidget
	natural render.Size
	draws   int
}

func newDrawCounter(id string, w, h int) *drawCounter {
	return &drawCounter{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

func (d *drawCounter) Measure(render.Constraints) render.Size { return d.natural }
func (d *drawCounter) Layout(r render.Rect)                   { d.SetBounds(r) }
func (d *drawCounter) Draw(canvas.Surface)                    { d.draws++ }

// TestGraph_FrameCachesInnerAcrossStaticFrames is the regression test for the
// dirty-gated card cache: a node's inner subtree must rasterise once and then
// be reused on subsequent frames when nothing changed — otherwise pan/zoom
// repaint every card's full widget tree every frame (the original slowness).
func TestGraph_FrameCachesInnerAcrossStaticFrames(t *testing.T) {
	g := NewGraph("g")
	dc := newDrawCounter("inner", 80, 40)
	if err := g.AddNode(&GraphNode{NodeID: "n", X: 10, Y: 10, W: 80, H: 40, Widget: dc}); err != nil {
		t.Fatalf("add node: %v", err)
	}
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	screen := gpu.NewEbitenSurface(ebiten.NewImage(400, 400))

	// First frame rasterises the card into the cache.
	g.Draw(screen)
	if dc.draws != 1 {
		t.Fatalf("after first Draw: inner drew %d times, want 1", dc.draws)
	}

	// Second frame with no change must reuse the cache — the whole point.
	g.Draw(screen)
	if dc.draws != 1 {
		t.Fatalf("static second Draw re-rasterised the card: inner drew %d times, want 1 (cache miss)", dc.draws)
	}

	// A repaint request anywhere in the subtree invalidates the cache.
	dc.RepaintSelf()
	g.Draw(screen)
	if dc.draws != 2 {
		t.Fatalf("after RepaintSelf: inner drew %d times, want 2 (cache should have been invalidated)", dc.draws)
	}

	// ...and then it goes quiet again.
	g.Draw(screen)
	if dc.draws != 2 {
		t.Fatalf("second static Draw after repaint re-rasterised: inner drew %d times, want 2", dc.draws)
	}
}

// TestGraph_FrameCacheSurvivesPanAndZoom guards the primary win: panning and
// zooming move/scale the cached composite but must not re-rasterise the card,
// since neither changes the node's native-space content.
func TestGraph_FrameCacheSurvivesPanAndZoom(t *testing.T) {
	g := NewGraph("g")
	dc := newDrawCounter("inner", 80, 40)
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 10, Y: 10, W: 80, H: 40, Widget: dc})
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	screen := gpu.NewEbitenSurface(ebiten.NewImage(400, 400))
	g.Draw(screen) // prime the cache
	if dc.draws != 1 {
		t.Fatalf("prime: inner drew %d times, want 1", dc.draws)
	}

	// Pan: shift the viewport, relayout, redraw. The node stays on-screen.
	g.PanX, g.PanY = 5, 5
	g.Layout(g.Bounds())
	g.Draw(screen)

	// Zoom: same renderScale, so only the composite scale changes.
	g.Zoom = 1.5
	g.Layout(g.Bounds())
	g.Draw(screen)

	if dc.draws != 1 {
		t.Errorf("pan/zoom re-rasterised the card: inner drew %d times, want 1", dc.draws)
	}
}
