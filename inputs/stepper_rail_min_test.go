package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

// TestHorizontalStepperMinFitsItsRail pins the automatic minimum: a
// horizontal Stepper built through the catalog with its Starter applied
// declares enough width for its rail, so laying it out at 10,10 48x240
// raised to Hints.Min keeps every step node inside the Stepper's bounds.
// An owner's own SetMinSize is never overwritten by a later Measure.
func TestHorizontalStepperMinFitsItsRail(t *testing.T) {
	withStepperTheme(t)
	entry, ok := catalog.Get("Stepper")
	if !ok {
		t.Fatal("Stepper is not registered")
	}
	w := entry.New("Stepper1")
	if err := catalog.ApplyStarter(w, "Stepper"); err != nil {
		t.Fatalf("ApplyStarter: %v", err)
	}
	s, ok := w.(*Stepper)
	if !ok {
		t.Fatalf("catalog New returned %T, want *Stepper", w)
	}

	s.Measure(render.Constraints{MaxW: 48})
	min := s.Hints.Min
	if min.W <= 48 {
		t.Fatalf("Hints.Min.W = %d, want above the 48px probe width", min.W)
	}
	lw, lh := 48, 240
	if min.W > lw {
		lw = min.W
	}
	if min.H > lh {
		lh = min.H
	}
	s.Layout(render.Rect{X: 10, Y: 10, W: lw, H: lh})

	b := s.Bounds()
	for i, n := range s.nodes {
		nb := n.Bounds()
		if nb.X < b.X || nb.Y < b.Y || nb.Right() > b.Right() || nb.Bottom() > b.Bottom() {
			t.Errorf("step %d bounds %v outside stepper bounds %v", i, nb, b)
		}
	}

	s.SetMinSize(500, 0)
	s.Measure(render.Constraints{MaxW: 48})
	if got := s.Hints.Min.W; got != 500 {
		t.Fatalf("Hints.Min.W = %d after SetMinSize(500, 0), want 500", got)
	}
}
