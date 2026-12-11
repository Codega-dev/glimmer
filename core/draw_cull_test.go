package core

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// drawSpy records Draw calls without rasterising anything, so it can
// run under plain `go test` (no game loop, no display) — the point is to
// observe whether DrawChildrenClipped decided to draw the child, not to
// rasterise anything.
type drawSpy struct {
	*BaseWidget
	drawn int
}

func (d *drawSpy) Draw(canvas.Surface) { d.drawn++ }

func spy(id string, b render.Rect) *drawSpy {
	s := &drawSpy{BaseWidget: NewBaseWidget(id)}
	s.SetBounds(b)
	return s
}

// TestDrawChildrenClipped_CullsOffViewport is a regression test for the base
// culling primitive: a child whose bounds don't overlap the clip must be
// skipped before Draw, not merely pixel-clipped. Without the cull, a panned
// canvas walks every off-screen card's subtree every frame.
func TestDrawChildrenClipped_CullsOffViewport(t *testing.T) {
	clip := render.Rect{X: 0, Y: 0, W: 100, H: 100}

	inside := spy("inside", render.Rect{X: 10, Y: 10, W: 20, H: 20})
	partial := spy("partial", render.Rect{X: 90, Y: 90, W: 40, H: 40}) // straddles the edge
	outside := spy("outside", render.Rect{X: 200, Y: 200, W: 20, H: 20})
	edgeTouch := spy("edgeTouch", render.Rect{X: 100, Y: 10, W: 20, H: 20}) // touches right edge only
	hidden := spy("hidden", render.Rect{X: 5, Y: 5, W: 10, H: 10})
	hidden.SetVisible(false)

	img := canvas.NewCPUSurface(100, 100)
	DrawChildrenClipped(img, clip, []Widget{inside, partial, outside, edgeTouch, hidden})

	if inside.drawn != 1 {
		t.Errorf("visible in-viewport child: drawn=%d, want 1", inside.drawn)
	}
	if partial.drawn != 1 {
		t.Errorf("edge-straddling child must draw: drawn=%d, want 1", partial.drawn)
	}
	if outside.drawn != 0 {
		t.Errorf("off-viewport child was not culled: drawn=%d, want 0", outside.drawn)
	}
	if edgeTouch.drawn != 0 {
		t.Errorf("edge-touching (zero overlap) child was not culled: drawn=%d, want 0", edgeTouch.drawn)
	}
	if hidden.drawn != 0 {
		t.Errorf("hidden child drew: drawn=%d, want 0", hidden.drawn)
	}
}
