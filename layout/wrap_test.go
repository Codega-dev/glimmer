package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// alignFake is a FakeLeaf with an alignment box: insets above and below the
// visible box, as a labelled field reports.
type alignFake struct {
	*testutil.FakeLeaf
	top, bottom int
}

func (a *alignFake) AlignInsets(_ int) (int, int) { return a.top, a.bottom }
func (a *alignFake) FillsAlignBand()              {}

// bandFake is a FakeLeaf that fills the row's alignment band (a Button).
type bandFake struct {
	*testutil.FakeLeaf
	top, bottom int
}

func (b *bandFake) AlignInsets(_ int) (int, int) { return b.top, b.bottom }
func (b *bandFake) FillsAlignBand()              {}

// TestWrapLayout_FlowsAndWraps verifies the core flex-wrap behaviour: children
// pack left-to-right and wrap to the next row once the next child would exceed
// the available width. Five 160-wide children in a 500-wide area fit three per
// row (160*3 + 8*2 = 496 ≤ 500), so the fourth wraps.
func TestWrapLayout_FlowsAndWraps(t *testing.T) {
	w := NewWrapLayout(8, 8)
	kids := []core.Widget{
		testutil.NewFakeLeaf("c0", 160, 40),
		testutil.NewFakeLeaf("c1", 160, 40),
		testutil.NewFakeLeaf("c2", 160, 40),
		testutil.NewFakeLeaf("c3", 160, 40),
		testutil.NewFakeLeaf("c4", 160, 40),
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})

	// Row 1: c0,c1,c2 at x = 0, 168, 336; y = 0.
	for i, wantX := range []int{0, 168, 336} {
		if b := kids[i].Bounds(); b.X != wantX || b.Y != 0 {
			t.Errorf("c%d: got (%d,%d), want (%d,0)", i, b.X, b.Y, wantX)
		}
	}
	// Row 2: c3,c4 wrapped to y = 48 (row1 height 40 + spacingY 8), x = 0, 168.
	for i, wantX := range []int{0, 168} {
		if b := kids[3+i].Bounds(); b.X != wantX || b.Y != 48 {
			t.Errorf("c%d: got (%d,%d), want (%d,48)", 3+i, b.X, b.Y, wantX)
		}
	}
}

// TestWrapLayout_DoesNotStretchToFill documents that a wrap row leaves trailing
// space: children keep their measured width, so when a row's content is narrower
// than the area there is no justify/stretch — the gap on the right is expected.
// TestWrapLayout_AlignBandCentresRow verifies a labelled field, an unlabelled
// field and a button on one wrapped row share a centre within 1px: the
// labelled field's label and helper rows are taken out of the row's height,
// and the controls fill the shared band instead of the whole row.
func TestWrapLayout_AlignBandCentresRow(t *testing.T) {
	w := NewWrapLayout(8, 8)
	labelled := &alignFake{FakeLeaf: testutil.NewFakeLeaf("labelled", 160, 60), top: 20, bottom: 10}
	unlabelled := &alignFake{FakeLeaf: testutil.NewFakeLeaf("unlabelled", 160, 30)}
	button := &bandFake{FakeLeaf: testutil.NewFakeLeaf("button", 100, 30)}
	kids := []core.Widget{labelled, unlabelled, button}

	if got := w.Measure(kids, render.Constraints{MaxW: 500, MaxH: 200}); got.H != 60 {
		t.Fatalf("Measure H = %d, want 60 (20 above + 30 band + 10 below)", got.H)
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})

	// The band is 30 high, centred on the row's 60-high span: labelled spans
	// the full row, unlabelled and button occupy the 20..50 band.
	want := []render.Rect{
		{X: 0, Y: 0, W: 160, H: 60},
		{X: 168, Y: 20, W: 160, H: 30},
		{X: 336, Y: 20, W: 100, H: 30},
	}
	// Compare visible-box centres: a child's insets hang above and below its
	// box, so the box centre is the rect centre shifted by its insets.
	insets := [][2]int{{20, 10}, {0, 0}, {0, 0}}
	centres := make([]int, len(kids))
	for i, k := range kids {
		if got := k.Bounds(); got != want[i] {
			t.Errorf("child %d: got %+v, want %+v", i, got, want[i])
		}
		b := k.Bounds()
		centres[i] = b.Y + insets[i][0] + (b.H-insets[i][0]-insets[i][1])/2
	}
	for i := 1; i < len(centres); i++ {
		if d := centres[i] - centres[0]; d < -1 || d > 1 {
			t.Errorf("child %d box centre %d differs from child 0 box centre %d by %d, want within 1px", i, centres[i], centres[0], d)
		}
	}
}

// TestWrapLayout_SecondRowStartsAfterFirstRowHeight verifies two wrapped rows
// stack by the first row's full band height plus SpacingY, with no label or
// helper row cut: the second row starts below the first row's helper row.
func TestWrapLayout_SecondRowStartsAfterFirstRowHeight(t *testing.T) {
	w := NewWrapLayout(8, 8)
	labelled := &alignFake{FakeLeaf: testutil.NewFakeLeaf("labelled", 160, 60), top: 20, bottom: 10}
	unlabelled := &alignFake{FakeLeaf: testutil.NewFakeLeaf("unlabelled", 160, 30)}
	button := &bandFake{FakeLeaf: testutil.NewFakeLeaf("button", 100, 30)}
	second := &bandFake{FakeLeaf: testutil.NewFakeLeaf("second", 100, 30)}
	kids := []core.Widget{labelled, unlabelled, button, second}

	// Row 1 is 160+8+160+8+100 = 436 wide, so the fourth child wraps.
	if got := w.Measure(kids, render.Constraints{MaxW: 500, MaxH: 200}); got.H != 60+8+30 {
		t.Fatalf("Measure H = %d, want %d (first row 60 + spacing 8 + second row 30)", got.H, 60+8+30)
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})

	if got := kids[3].Bounds(); got != (render.Rect{X: 0, Y: 68, W: 100, H: 30}) {
		t.Errorf("second row child: got %+v, want {0 68 100 30} (first row height 60 + SpacingY 8)", got)
	}
	for i, k := range kids {
		if k.Bounds().Y+k.Bounds().H > 200 {
			t.Errorf("child %d extends past the arranged area: %+v", i, k.Bounds())
		}
	}
}

// TestWrapLayout_NoInsetsUnchanged verifies a wrap with no labelled fields
// lays out exactly as before: every child fills the row's full height.
func TestWrapLayout_NoInsetsUnchanged(t *testing.T) {
	w := NewWrapLayout(8, 8)
	kids := []core.Widget{
		testutil.NewFakeLeaf("a", 160, 40),
		testutil.NewFakeLeaf("b", 160, 30),
		testutil.NewFakeLeaf("c", 100, 50),
	}
	if got := w.Measure(kids, render.Constraints{MaxW: 500, MaxH: 200}); got != (render.Size{W: 436, H: 50}) {
		t.Fatalf("Measure = %+v, want {436 50} (widest child height, no insets)", got)
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})
	for i, want := range []render.Rect{
		{X: 0, Y: 0, W: 160, H: 50},
		{X: 168, Y: 0, W: 160, H: 50},
		{X: 336, Y: 0, W: 100, H: 50},
	} {
		if got := kids[i].Bounds(); got != want {
			t.Errorf("child %d: got %+v, want %+v", i, got, want)
		}
	}
}

// TestWrapLayout_NoInsetsIgnoresMaxH verifies a row with no insets lays out
// exactly as before the alignment band: a band filler (a Button or Chip) whose
// Hints.Max.H is below the row height still gets the full row height, with no
// Max.H clamp, beside a taller plain child.
func TestWrapLayout_NoInsetsIgnoresMaxH(t *testing.T) {
	w := NewWrapLayout(8, 8)
	filler := &bandFake{FakeLeaf: testutil.NewFakeLeaf("filler", 120, 24)}
	filler.SetMaxSize(120, 24) // pins Max.H below the row height
	tall := testutil.NewFakeLeaf("tall", 100, 50)
	kids := []core.Widget{filler, tall}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})
	for i, want := range []render.Rect{
		{X: 0, Y: 0, W: 120, H: 50},
		{X: 128, Y: 0, W: 100, H: 50},
	} {
		if got := kids[i].Bounds(); got != want {
			t.Errorf("child %d: got %+v, want %+v", i, got, want)
		}
	}
}

// TestWrapLayout_ContainerFillsInsetRow verifies that in a row with insets, a
// child with no insets that does not fill the band (a container or separator)
// still gets the full row height at the row's Y, while an inset child keeps
// its alignment-box placement.
func TestWrapLayout_ContainerFillsInsetRow(t *testing.T) {
	w := NewWrapLayout(8, 8)
	labelled := &alignFake{FakeLeaf: testutil.NewFakeLeaf("labelled", 160, 60), top: 20, bottom: 10}
	container := testutil.NewFakeLeaf("container", 100, 30)
	container.SetMaxSize(100, 30) // Max.H below the row height must not clamp it
	kids := []core.Widget{labelled, container}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})
	if got := kids[0].Bounds(); got != (render.Rect{X: 0, Y: 0, W: 160, H: 60}) {
		t.Errorf("labelled: got %+v, want {0 0 160 60}", got)
	}
	if got := kids[1].Bounds(); got != (render.Rect{X: 168, Y: 0, W: 100, H: 60}) {
		t.Errorf("container: got %+v, want {168 0 100 60} (full row height at row Y)", got)
	}
}

func TestWrapLayout_DoesNotStretchToFill(t *testing.T) {
	w := NewWrapLayout(8, 8)
	kids := []core.Widget{
		testutil.NewFakeLeaf("a", 160, 40),
		testutil.NewFakeLeaf("b", 160, 40),
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 900, H: 100})

	last := kids[1].Bounds()
	if last.W != 160 {
		t.Errorf("child kept measured width 160, got %d (wrap must not stretch)", last.W)
	}
	if right := last.Right(); right >= 900 {
		t.Errorf("row should leave trailing space in a 900-wide area, content ends at %d", right)
	}
}
