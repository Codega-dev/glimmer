package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// previewedGrid builds the grid through the catalog entry's New and seeds
// sample rows the way a design surface does, so the tests below measure the
// widget a host actually sees.
func previewedGrid(t *testing.T, id string) *PropertyGrid {
	t.Helper()
	entry, ok := catalog.Get("PropertyGrid")
	if !ok {
		t.Fatal(`catalog.Get("PropertyGrid") reported no entry`)
	}
	w := entry.New(id)
	core.PreviewTree(w)
	g, ok := w.(*PropertyGrid)
	if !ok {
		t.Fatalf("PropertyGrid entry built %T, want *PropertyGrid", w)
	}
	return g
}

func TestPropertyGridKeepsMinSize(t *testing.T) {
	g := previewedGrid(t, "pg-min")
	sz := g.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if sz.W < 8 || sz.H < 8 {
		t.Errorf("Measure(1x1) = %dx%d, want both axes at least 8", sz.W, sz.H)
	}
}

func TestPropertyGridKeepsChildrenInsideAtHostileSizes(t *testing.T) {
	for _, r := range []render.Rect{
		{X: 10, Y: 10, W: 380, H: 280},
		{X: 10, Y: 10, W: 320, H: 48},
		{X: 10, Y: 10, W: 48, H: 240},
		{X: 10, Y: 10, W: 72, H: 72},
	} {
		g := previewedGrid(t, "pg-hostile")
		g.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		if m := g.Base().Hints.Min; m.W > r.W {
			r.W = m.W
		}
		if m := g.Base().Hints.Min; m.H > r.H {
			r.H = m.H
		}
		g.Layout(r)
		assertInsideBounds(t, g, r)
	}
}

// assertInsideBounds walks parent's descendants: every widget with positive
// bounds lies inside its parent's bounds, except on an axis the parent itself
// reports as scrolling.
func assertInsideBounds(t *testing.T, parent core.Widget, r render.Rect) {
	t.Helper()
	pb := parent.Bounds()
	sx, sy := scrollsX(parent), scrollsY(parent)
	for _, ch := range parent.Children() {
		cb := ch.Bounds()
		if cb.W <= 0 || cb.H <= 0 {
			continue
		}
		if !sx && (cb.X < pb.X || cb.Right() > pb.Right()) {
			t.Errorf("at %+v: child %q %+v escapes %q %+v on X", r, ch.ID(), cb, parent.ID(), pb)
		}
		if !sy && (cb.Y < pb.Y || cb.Bottom() > pb.Bottom()) {
			t.Errorf("at %+v: child %q %+v escapes %q %+v on Y", r, ch.ID(), cb, parent.ID(), pb)
		}
		assertInsideBounds(t, ch, r)
	}
}

func scrollsX(w core.Widget) bool {
	s, ok := w.(interface{ ScrollsX() bool })
	return ok && s.ScrollsX()
}

func scrollsY(w core.Widget) bool {
	s, ok := w.(interface{ ScrollsY() bool })
	return ok && s.ScrollsY()
}
