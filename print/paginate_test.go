package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func leaves(hs ...int) []core.Widget {
	out := make([]core.Widget, len(hs))
	for i, h := range hs {
		out[i] = testutil.NewFakeLeaf(string(rune('a'+i)), 100, h)
	}
	return out
}

func hintMap(m map[string]print.BreakHint) print.HintFunc {
	return func(w core.Widget) print.BreakHint {
		if h, ok := m[w.ID()]; ok {
			return h
		}
		return print.BreakHint{KeepTogether: true}
	}
}

func TestPaginateEmpty(t *testing.T) {
	if got := print.Paginate(nil, nil, 100, 100); got != nil {
		t.Errorf("nil input = %v, want nil", got)
	}
	if got := print.Paginate(leaves(10), nil, 0, 100); got != nil {
		t.Errorf("zero width = %v, want nil", got)
	}
}

func TestPaginateSinglePage(t *testing.T) {
	pages := print.Paginate(leaves(30, 40, 20), nil, 200, 200)
	if len(pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(pages))
	}
	it := pages[0].Items
	if len(it) != 3 {
		t.Fatalf("items = %d, want 3", len(it))
	}
	// Y accumulates in document order; widths measured at content width.
	wantY := []int{0, 30, 70}
	for i, w := range wantY {
		if it[i].Bounds.Y != w {
			t.Errorf("item %d Y = %d, want %d", i, it[i].Bounds.Y, w)
		}
		if it[i].Overflow {
			t.Errorf("item %d Overflow set, want false", i)
		}
	}
}

func TestPaginateFlow(t *testing.T) {
	pages := print.Paginate(leaves(60, 60, 60), nil, 200, 100)
	if len(pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(pages))
	}
	for i, p := range pages {
		if len(p.Items) != 1 {
			t.Errorf("page %d items = %d, want 1", i, len(p.Items))
		}
		if p.Items[0].Bounds.Y != 0 {
			t.Errorf("page %d Y = %d, want 0 (fresh page)", i, p.Items[0].Bounds.Y)
		}
	}
}

func TestPaginateBreakBeforeAfter(t *testing.T) {
	chs := leaves(30, 30, 30)
	pages := print.Paginate(chs, hintMap(map[string]print.BreakHint{
		"b": {BreakBefore: true, KeepTogether: true},
	}), 200, 200)
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(pages))
	}
	if len(pages[0].Items) != 1 || len(pages[1].Items) != 2 {
		t.Fatalf("split = %d+%d, want 1+2", len(pages[0].Items), len(pages[1].Items))
	}

	pages = print.Paginate(chs, hintMap(map[string]print.BreakHint{
		"a": {BreakAfter: true, KeepTogether: true},
	}), 200, 200)
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(pages))
	}
	if len(pages[0].Items) != 1 || len(pages[1].Items) != 2 {
		t.Fatalf("split = %d+%d, want 1+2", len(pages[0].Items), len(pages[1].Items))
	}
}

func TestPaginateTrailingBreakAfterEmitsNoEmptyPage(t *testing.T) {
	chs := leaves(30, 30)
	pages := print.Paginate(chs, hintMap(map[string]print.BreakHint{
		"b": {BreakAfter: true, KeepTogether: true},
	}), 200, 200)
	if len(pages) != 1 {
		t.Fatalf("pages = %d, want 1 (no trailing empty page)", len(pages))
	}
}

func TestPaginateOversizeOverflow(t *testing.T) {
	pages := print.Paginate(leaves(30, 500, 30), nil, 200, 200)
	if len(pages) != 3 {
		t.Fatalf("pages = %d, want 3", len(pages))
	}
	if !pages[1].Items[0].Overflow {
		t.Error("oversize block Overflow not set")
	}
	if len(pages[1].Items) != 1 {
		t.Errorf("overflow page items = %d, want 1 (alone)", len(pages[1].Items))
	}
}

// hintLeaf carries its own contract via Provider.
type hintLeaf struct {
	*testutil.FakeLeaf
	hint print.BreakHint
}

func (h *hintLeaf) PrintHint() print.BreakHint { return h.hint }

func TestPaginateProviderHint(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 30)
	b := &hintLeaf{FakeLeaf: testutil.NewFakeLeaf("b", 100, 30), hint: print.BreakHint{BreakBefore: true, KeepTogether: true}}
	pages := print.Paginate([]core.Widget{a, b}, nil, 200, 200)
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want 2 (provider BreakBefore honoured)", len(pages))
	}
}

// splitLeaf is a Splitter test double: the first SplitPrint divides it,
// the tail is atomic.
type splitLeaf struct {
	*testutil.FakeLeaf
	headH, totalH int
	tail          *testutil.FakeLeaf
}

func newSplitLeaf(id string, w, totalH, headH int) *splitLeaf {
	return &splitLeaf{
		FakeLeaf: testutil.NewFakeLeaf(id, w, totalH),
		headH:    headH, totalH: totalH,
		tail: testutil.NewFakeLeaf(id+"-tail", w, totalH-headH),
	}
}

func (s *splitLeaf) SplitPrint(availW, availH int) (core.Widget, core.Widget, bool) {
	if availH < s.headH {
		return nil, nil, false
	}
	return testutil.NewFakeLeaf(s.ID()+"-head", availW, s.headH), s.tail, true
}

func TestPaginateSplitterHonouredWhenSplittable(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 60)
	b := newSplitLeaf("b", 100, 80, 40) // head 40 fits the 40 remainder
	pages := print.Paginate([]core.Widget{a, b}, func(w core.Widget) print.BreakHint {
		return print.BreakHint{} // KeepTogether false: splittable
	}, 200, 100)
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(pages))
	}
	if len(pages[0].Items) != 2 {
		t.Fatalf("page 0 items = %d, want 2 (a + head)", len(pages[0].Items))
	}
	if len(pages[1].Items) != 1 || pages[1].Items[0].Bounds.H != 40 {
		t.Fatalf("page 1 = %+v, want the 40px tail", pages[1].Items)
	}
}

func TestPaginateSplitterIgnoredWhenKeptTogether(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 60)
	b := newSplitLeaf("b", 100, 80, 40)
	pages := print.Paginate([]core.Widget{a, b}, nil, 200, 100)
	if len(pages) != 2 {
		t.Fatalf("pages = %d, want 2", len(pages))
	}
	if len(pages[0].Items) != 1 || len(pages[1].Items) != 1 {
		t.Fatalf("split = %d+%d, want 1+1 (kept together)", len(pages[0].Items), len(pages[1].Items))
	}
}

func TestPaginateSkipsNils(t *testing.T) {
	pages := print.Paginate([]core.Widget{nil, testutil.NewFakeLeaf("a", 100, 10), nil}, nil, 200, 200)
	if len(pages) != 1 || len(pages[0].Items) != 1 {
		t.Fatalf("pages = %v, want 1 page with 1 item", pages)
	}
}

func TestPaginateBoundsWithinContent(t *testing.T) {
	spec := print.A4()
	pages := print.Paginate(leaves(400, 400, 400, 100), nil, spec.ContentW(), spec.ContentH())
	content := render.Rect{X: 0, Y: 0, W: spec.ContentW(), H: spec.ContentH()}
	for i, p := range pages {
		for _, it := range p.Items {
			b := it.Bounds
			if it.Overflow {
				continue
			}
			if b.X < 0 || b.Y < 0 || b.Right() > content.Right() || b.Bottom() > content.Bottom() {
				t.Errorf("page %d item %q %v outside content %v", i, it.Widget.ID(), b, content)
			}
		}
	}
}
