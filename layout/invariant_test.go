package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestVerticalLayout_AlignStretchHonorsStretchHints documents the package
// invariant about cross-axis alignment that the canvas root got wrong: when
// CrossAlign is AlignStretch (the default), every child receives the full
// available cross-axis span regardless of its natural width — this is what
// makes a forced StretchH=1 on a wrapper child actually fill its parent.
//
// Reverting [layout/vertical.go] to set NewVerticalLayout's default
// CrossAlign to AlignStart, or constructing one manually with
// CrossAlign=AlignStart, makes the AlignStretch case here fail.
func TestVerticalLayout_AlignStretchHonorsStretchHints(t *testing.T) {
	stretchy := testutil.NewFakeLeaf("stretchy", 50, 30)
	stretchy.SetStretch(1, 0)
	root := testutil.NewFakeContainer("root", stretchy)

	vl := NewVerticalLayout(0)
	// Default CrossAlign is AlignStretch.
	vl.Arrange([]core.Widget{stretchy}, render.Rect{X: 0, Y: 0, W: 200, H: 100})

	if got := stretchy.Bounds().W; got != 200 {
		t.Fatalf("AlignStretch: child width should fill the cross axis (200), got %d", got)
	}

	// AlignStart: child retains its natural width even with StretchH=1 set.
	// This is the trap that the canvas hit; documenting it here so the
	// next caller sees the rule.
	vl2 := NewVerticalLayout(0)
	vl2.CrossAlign = core.AlignStart
	stretchy2 := testutil.NewFakeLeaf("stretchy2", 50, 30)
	stretchy2.SetStretch(1, 0)
	vl2.Arrange([]core.Widget{stretchy2}, render.Rect{X: 0, Y: 0, W: 200, H: 100})

	if got := stretchy2.Bounds().W; got != 50 {
		t.Fatalf("AlignStart: child width should stay natural (50) regardless of StretchH, got %d", got)
	}
	_ = root
}

// TestVerticalLayout_BoundsContainment uses the testutil invariant assertion
// to verify the package-level invariant: after Arrange, every child's
// bounds is contained within the area passed to Arrange. This holds for
// every layout in this package.
func TestVerticalLayout_BoundsContainment(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 30, 30)
	b := testutil.NewFakeLeaf("b", 40, 30)
	root := testutil.NewFakeContainer("root", a, b)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	vl := NewVerticalLayout(5)
	vl.Arrange([]core.Widget{a, b}, root.Bounds())

	testutil.AssertBoundsContainment(t, root)
}

// TestHorizontalLayout_BoundsContainment mirrors the above for the
// horizontal axis.
func TestHorizontalLayout_BoundsContainment(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 30, 30)
	b := testutil.NewFakeLeaf("b", 40, 30)
	root := testutil.NewFakeContainer("root", a, b)
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	hl := NewHorizontalLayout(5)
	hl.Arrange([]core.Widget{a, b}, root.Bounds())

	testutil.AssertBoundsContainment(t, root)
}
