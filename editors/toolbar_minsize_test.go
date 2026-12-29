package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestEditorToolbarKeepsMinSize guards the size floor the constructor owns:
// a toolbar declared before its editor (the catalog form) has no sections yet,
// so nothing but its own minimum keeps it visible under a tight constraint.
func TestEditorToolbarKeepsMinSize(t *testing.T) {
	w, ok := catalog.Get("EditorToolbar")
	if !ok {
		t.Fatal("EditorToolbar is not registered")
	}
	unbound := w.New("tb")
	core.PreviewTree(unbound)
	if s := unbound.Measure(render.Constraints{MaxW: 1, MaxH: 1}); s.W < 8 || s.H < 8 {
		t.Errorf("unbound toolbar under 1x1 measured %dx%d, want both axes >= 8", s.W, s.H)
	}

	ed := NewEditorFromSource("ed", "x", MarkdownFlavor{})
	defer ed.Close()
	bound := NewEditorToolbar(ed)
	core.PreviewTree(bound)
	if s := bound.Measure(render.Constraints{MaxW: 1, MaxH: 1}); s.W < 8 || s.H < 8 {
		t.Errorf("bound toolbar under 1x1 measured %dx%d, want both axes >= 8", s.W, s.H)
	}
}

// TestEditorToolbarMinDoesNotChangeBoundMeasure pins the other half of the
// floor: once commands exist the bar measures well past the minimum on both
// axes, so the hint must not inflate a bound toolbar's natural size.
func TestEditorToolbarMinDoesNotChangeBoundMeasure(t *testing.T) {
	ed := NewEditorFromSource("ed", "x", MarkdownFlavor{})
	defer ed.Close()
	tb := NewEditorToolbar(ed)
	c := render.Constraints{MaxW: 2000, MaxH: 2000}
	want := tb.Bar().Measure(c)
	want.H = themedToolbar().BarHeight
	if got := tb.Measure(c); got != want {
		t.Errorf("bound toolbar under wide constraint measured %v, bar %v — the minimum inflated it", got, want)
	}
}
