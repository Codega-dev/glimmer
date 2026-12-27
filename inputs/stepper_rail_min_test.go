package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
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

// TestHorizontalStepperMinIgnoresContentNaturalHeight pins that a horizontal
// Stepper's automatic minimum height only adds the content stack's declared
// Hints.Min.H, never the pages' natural height. Three pages with natural
// height 2000+ and no declared minimum must not push the minimum anywhere
// near that 2000, let alone past the 700px dialog box: the content is fitted
// under the header at layout time, not floored on. The width rule from the
// rail minimum is unchanged.
func TestHorizontalStepperMinIgnoresContentNaturalHeight(t *testing.T) {
	withStepperTheme(t)
	s := NewStepper("dialog")
	for i := 0; i < 3; i++ {
		s.AddStep("Step", testutil.NewFakeLeaf("page", 400, 2000+i*100))
	}
	if s.Stack().Hints.Min.H != 0 {
		t.Fatalf("content stack Hints.Min.H = %d, want 0 (pages declare no minimum)", s.Stack().Hints.Min.H)
	}

	s.Measure(render.Constraints{MaxW: 1000, MaxH: 700})
	min := s.Hints.Min

	// Recompute the rail rule independently: tallest node, unconstrained.
	tok := theme.Active().Tokens
	tallest := 0
	wantW := 0
	for i, n := range s.nodes {
		sz := n.Measure(render.Constraints{})
		wantW += sz.W
		if i < len(s.nodes)-1 {
			wantW += tok.Space(6)
		}
		if sz.H > tallest {
			tallest = sz.H
		}
	}
	if wantH := tallest + tok.Space(3) + s.Stack().Hints.Min.H; min.H > wantH {
		t.Fatalf("Hints.Min.H = %d, want at most %d (tallest node %d + Space(3) + content stack min %d)",
			min.H, wantH, tallest, s.Stack().Hints.Min.H)
	}
	if min.H >= 700 {
		t.Fatalf("Hints.Min.H = %d, want well below 700 (content natural height leaked into the minimum)", min.H)
	}
	if min.W != wantW {
		t.Fatalf("Hints.Min.W = %d, want %d (nodes' widths + (n-1)*Space(6))", min.W, wantW)
	}

	s.Layout(render.Rect{X: 0, Y: 0, W: 1000, H: 700})
	b := s.Bounds()
	for i, n := range s.nodes {
		nb := n.Bounds()
		if nb.X < b.X || nb.Y < b.Y || nb.Right() > b.Right() || nb.Bottom() > b.Bottom() {
			t.Errorf("step %d bounds %v outside stepper bounds %v", i, nb, b)
		}
	}
}
