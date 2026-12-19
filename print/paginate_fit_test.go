package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
)

// shrinker is a block that fits any height by shrinking to it.
type shrinker struct {
	*core.BaseWidget
	h, asked int
}

func newShrinker(h int) *shrinker { return &shrinker{BaseWidget: core.NewBaseWidget("shrinker"), h: h} }

func (s *shrinker) Measure(render.Constraints) render.Size { return render.Size{W: 10, H: s.h} }
func (s *shrinker) FitPrint(_, availH int) core.Widget {
	s.asked++
	return newShrinker(availH)
}

// stubborn is a Fitter that answers with something no smaller.
type stubborn struct{ *shrinker }

func (s stubborn) FitPrint(int, int) core.Widget { return newShrinker(s.h) }

// TestPaginateShrinksUnderItsHeading: a block too tall for a sheet shares one
// with the headings that introduce it.
func TestPaginateShrinksUnderItsHeading(t *testing.T) {
	blocks := append(leaves(60, 10, 10), newShrinker(300))
	hint := func(w core.Widget) print.BreakHint {
		return print.BreakHint{KeepWithNext: w == blocks[1] || w == blocks[2]}
	}
	pages := print.Paginate(blocks, hint, 100, 100)
	if len(pages) != 2 || len(pages[1].Items) != 3 {
		t.Fatalf("sheets = %+v, want the two headings and the block together on the second", pages)
	}
	if it := pages[1].Items[2]; it.Overflow || it.Bounds.Y != 20 || it.Bounds.H != 80 {
		t.Errorf("the block is %+v, want the 80 left under its headings", it)
	}
}

// TestPaginateHeadingsThatFillASheetMoveOn: less than half a sheet under the
// headings is too little to shrink to.
func TestPaginateHeadingsThatFillASheetMoveOn(t *testing.T) {
	blocks := append(leaves(70), newShrinker(90))
	hint := func(w core.Widget) print.BreakHint { return print.BreakHint{KeepWithNext: w == blocks[0]} }
	pages := print.Paginate(blocks, hint, 100, 100)
	if len(pages) != 2 || pages[1].Items[0].Bounds.H != 90 {
		t.Errorf("sheets = %+v, want the block whole on its own", pages)
	}
}

// TestPaginateIgnoresAFitThatDoesNotFit ends, and reports the overflow.
func TestPaginateIgnoresAFitThatDoesNotFit(t *testing.T) {
	pages := print.Paginate([]core.Widget{stubborn{newShrinker(300)}}, nil, 100, 100)
	if len(pages) != 1 || !pages[0].Items[0].Overflow {
		t.Errorf("sheets = %+v, want one with an overflow", pages)
	}
}

// TestPaginateLeavesSmallBlocksAlone: a block that fits a sheet of its own is
// moved there, not made smaller.
func TestPaginateLeavesSmallBlocksAlone(t *testing.T) {
	s := newShrinker(90)
	pages := print.Paginate(append(leaves(60), s), nil, 100, 100)
	if s.asked != 0 || len(pages) != 2 || pages[1].Items[0].Widget != core.Widget(s) {
		t.Errorf("asked %d times, sheets = %+v", s.asked, pages)
	}
}

// TestSectionsReportNoRoom: a running header and footer taller than the sheet
// are an error, not a document without the pages.
func TestSectionsReportNoRoom(t *testing.T) {
	tall := func(print.PageContext) core.Widget { return newShrinker(2000) }
	sections := []print.Section{{Blocks: leaves(10)}}
	if _, err := print.RenderSections(sections, print.A4(), print.Options{Header: tall}); err == nil {
		t.Error("no error for a header that fills the sheet")
	}
	if sections[0].Header != nil {
		t.Error("RenderSections changed the sections it was given")
	}
	if _, err := print.RenderSections(nil, print.A4(), print.Options{}); err == nil {
		t.Error("no error for a document without sheets")
	}
}
