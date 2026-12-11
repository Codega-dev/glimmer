package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// wrapLeaf is a height-for-width fake: it lays out area pixels of "text" in
// lines lineH tall, filling whatever width it is offered. Narrower means more
// lines, so its height depends on the width it is measured at.
type wrapLeaf struct {
	*core.BaseWidget
	area  int
	lineH int
}

func newWrapLeaf(id string, area, lineH int) *wrapLeaf {
	return &wrapLeaf{BaseWidget: core.NewBaseWidget(id), area: area, lineH: lineH}
}

func (f *wrapLeaf) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		// Unbounded: one line holding all of the text.
		w = f.area
	}
	lines := (f.area + w - 1) / w
	return f.ClampToHints(render.Size{W: w, H: lines * f.lineH}, c)
}

func (f *wrapLeaf) Layout(r render.Rect) { f.BaseWidget.SetBounds(r) }

// assertLaidOutAtLeastMeasured fails if any child's laid-out height is less
// than its own Measure at the width it was laid out at.
func assertLaidOutAtLeastMeasured(t *testing.T, children []core.Widget, label string) {
	t.Helper()
	for _, ch := range children {
		b := ch.Bounds()
		need := ch.Measure(render.Constraints{MaxW: b.W}).H
		if b.H < need {
			t.Errorf("%s: child %q laid out %dx%d, needs %d at that width", label, ch.ID(), b.W, b.H, need)
		}
	}
}

// TestHorizontalLayout_MeasureCoversShrunkWrapChild: a fixed-width stripe
// beside a wrapping child (the comment-row shape). The wrapping child
// measures as wide as the row, so Arrange shrinks it by the stripe's width;
// the height Measure reports must cover the extra line that costs.
func TestHorizontalLayout_MeasureCoversShrunkWrapChild(t *testing.T) {
	for _, align := range []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd} {
		for _, spacing := range []int{0, 4} {
			for w := 60; w <= 600; w++ {
				stripe := newFakeLeaf("stripe", 4, 1)
				stripe.SetMinSize(4, 0)
				stripe.SetMaxSize(4, 0)
				body := newWrapLeaf("body", 1500, 20)
				body.SetStretch(1, 0)
				children := []core.Widget{stripe, body}

				hl := NewHorizontalLayout(spacing)
				hl.CrossAlign = align
				sz := hl.Measure(children, render.Constraints{MaxW: w})
				hl.Arrange(children, render.Rect{W: w, H: sz.H})
				assertLaidOutAtLeastMeasured(t, children, "")
				if t.Failed() {
					t.Fatalf("align=%v spacing=%d w=%d: measured %v", align, spacing, w, sz)
				}
			}
		}
	}
}

// TestHorizontalLayout_MeasureWidthUnchangedByResolution: the width Measure
// reports stays the children's natural widths summed, even when Arrange would
// shrink them, so a Container can still report content wider than its
// constraint.
func TestHorizontalLayout_MeasureWidthUnchangedByResolution(t *testing.T) {
	a := newFakeLeaf("a", 300, 10)
	b := newWrapLeaf("b", 1000, 20)
	hl := NewHorizontalLayout(5)
	hl.InnerPadding = render.Box{Left: 2, Right: 3, Top: 1, Bottom: 1}
	sz := hl.Measure([]core.Widget{a, b}, render.Constraints{MaxW: 400})
	// b is offered the inner width 395; a 300 + spacing 5 + b 395 + padding 5.
	if sz.W != 300+5+395+5 {
		t.Fatalf("W = %d, want %d", sz.W, 300+5+395+5)
	}
	if !a.Bounds().IsEmpty() || !b.Bounds().IsEmpty() {
		t.Fatalf("Measure changed layout state: a=%v b=%v", a.Bounds(), b.Bounds())
	}
}

// widestLineLeaf reports its widest line, a few pixels narrower than it was
// offered, as its width, yet needs another line when offered exactly that
// width (the read-only editor in a comment row does this).
type widestLineLeaf struct {
	*core.BaseWidget
}

func (f *widestLineLeaf) Measure(c render.Constraints) render.Size {
	if c.MaxW <= 0 || c.MaxW >= 200 {
		return render.Size{W: 196, H: 40}
	}
	return render.Size{W: c.MaxW - 4, H: 60}
}

func (f *widestLineLeaf) Layout(r render.Rect) { f.BaseWidget.SetBounds(r) }

// TestHorizontalLayout_MeasureCoversNarrowerNaturalWidth: a stripe beside a
// child that, offered the rest of the row, reports a width narrower than the
// offer. Nothing overflows and nothing stretches, so the child keeps its
// natural width, but it is measured there again: both Measure and Arrange
// size it from that second measurement.
func TestHorizontalLayout_MeasureCoversNarrowerNaturalWidth(t *testing.T) {
	stripe := newFakeLeaf("stripe", 4, 1)
	stripe.SetMinSize(4, 0)
	stripe.SetMaxSize(4, 0)
	body := &widestLineLeaf{BaseWidget: core.NewBaseWidget("body")}
	children := []core.Widget{stripe, body}

	hl := NewHorizontalLayout(0)
	sz := hl.Measure(children, render.Constraints{MaxW: 200})
	if sz.H != 60 {
		t.Fatalf("Measure H = %d, want 60 (body at its granted width 196)", sz.H)
	}
	hl.Arrange(children, render.Rect{W: 200, H: sz.H})
	assertLaidOutAtLeastMeasured(t, children, "w=200")
}
