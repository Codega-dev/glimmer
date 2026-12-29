package tests

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
)

// TestLeastSizeHoldsTheParts lays widgets of several parts out in little room, raised to
// the least size they declare as a layout does, and finds every part inside its parent
// where that does not scroll.
func TestLeastSizeHoldsTheParts(t *testing.T) {
	for _, name := range []string{"Deck", "DeckEditor", "SymbolPicker"} {
		entry, ok := catalog.Get(name)
		if !ok {
			t.Fatalf("no %s in the catalog", name)
		}
		for _, r := range []render.Rect{{W: 380, H: 280}, {W: 320, H: 48}, {W: 48, H: 240}, {W: 72, H: 72}, {W: 1100, H: 60}} {
			r.X, r.Y = 10, 10
			w := entry.New("least-" + name)
			for _, f := range entry.Starter.Fields {
				for _, spec := range entry.Fields {
					if spec.Name == f.Field {
						spec.Set(w, f.Value)
					}
				}
			}
			w.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
			least := w.Base().Hints.Min
			if least.W < 8 || least.H < 8 {
				t.Errorf("%s has no least size: %v", name, least)
			}
			r.W, r.H = max(r.W, least.W), max(r.H, least.H)
			w.Layout(r)
			partsInside(t, name, w)
		}
	}
}

func partsInside(t *testing.T, name string, parent core.Widget) {
	t.Helper()
	var x, y bool
	if s, ok := parent.(interface{ ScrollsX() bool }); ok {
		x = s.ScrollsX()
	}
	if s, ok := parent.(interface{ ScrollsY() bool }); ok {
		y = s.ScrollsY()
	}
	if _, ok := parent.(*editors.Editor); ok {
		y = true
	}
	pb := parent.Bounds()
	for _, child := range parent.Children() {
		cb := child.Bounds()
		if cb.W <= 0 || cb.H <= 0 {
			continue
		}
		if !x && (cb.X < pb.X || cb.Right() > pb.Right()) || !y && (cb.Y < pb.Y || cb.Bottom() > pb.Bottom()) {
			t.Errorf("%s: %s %v is not inside %s %v", name, child.ID(), cb, parent.ID(), pb)
		}
		partsInside(t, name, child)
	}
}
