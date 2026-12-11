package print_test

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/testutil"
)

// recordingChrome builds a fixed-height leaf per call and records contexts.
type recordingChrome struct {
	prefix string
	h      int
	ctxs   []print.PageContext
}

func (r *recordingChrome) build(ctx print.PageContext) core.Widget {
	r.ctxs = append(r.ctxs, ctx)
	return testutil.NewFakeLeaf(fmt.Sprintf("%s-%d", r.prefix, ctx.Page), 100, r.h)
}

func TestRenderDocumentChromeContexts(t *testing.T) {
	header, footer := &recordingChrome{prefix: "h", h: 20}, &recordingChrome{prefix: "f", h: 20}
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	root := testutil.NewFakeContainer("root",
		testutil.NewFakeLeaf("a", 100, 60),
		testutil.NewFakeLeaf("b", 100, 60),
		testutil.NewFakeLeaf("c", 100, 60),
	)
	res := print.RenderDocument(root, spec, print.Options{Header: header.build, Footer: footer.build})
	// Content space is 200-20-20=160: a+b fit page 1, c takes page 2.
	if len(res.Images) != 2 {
		t.Fatalf("pages = %d, want 2 (chrome reserves 40px)", len(res.Images))
	}
	for _, rec := range []*recordingChrome{header, footer} {
		if len(rec.ctxs) != 3 {
			t.Fatalf("%s builds = %d, want 3 (1 probe + 2 sheets)", rec.prefix, len(rec.ctxs))
		}
		// Probe first, then one build per sheet with true page numbers.
		got := rec.ctxs[1:]
		for i, ctx := range got {
			if ctx.Page != i+1 || ctx.Total != 2 || ctx.ContentW != 200 {
				t.Errorf("%s ctx %d = %+v, want {Page:%d Total:2 ContentW:200}",
					rec.prefix, i, ctx, i+1)
			}
		}
	}
}

func TestRenderDocumentNoChromeMatchesRenderPages(t *testing.T) {
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	mk := func() core.Widget {
		return testutil.NewFakeContainer("root", testutil.NewFakeLeaf("a", 100, 150))
	}
	bare := print.RenderDocument(mk(), spec, print.Options{})
	via := print.RenderPages(mk(), spec, nil)
	if len(bare.Images) != len(via.Images) || len(bare.Images) != 1 {
		t.Fatalf("bare=%d via=%d, want 1 and 1", len(bare.Images), len(via.Images))
	}
}

func TestRenderDocumentOversizeChromeDropped(t *testing.T) {
	big := func(ctx print.PageContext) core.Widget {
		return testutil.NewFakeLeaf("big", 100, 500)
	}
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	root := testutil.NewFakeContainer("root", testutil.NewFakeLeaf("a", 100, 60))
	res := print.RenderDocument(root, spec, print.Options{Header: big})
	if len(res.Images) != 1 {
		t.Fatalf("pages = %d, want 1 (500px chrome dropped, content bare)", len(res.Images))
	}
	if len(res.Overflow) != 0 {
		t.Errorf("overflow = %+v, want none", res.Overflow)
	}
}

func TestRenderDocumentNilChromeSheetTolerated(t *testing.T) {
	sometimes := func(ctx print.PageContext) core.Widget {
		if ctx.Total == 1 {
			// Probe sees a bare sheet count; reserve space anyway.
			return testutil.NewFakeLeaf("f-probe", 100, 20)
		}
		if ctx.Page == 1 {
			return nil
		}
		return testutil.NewFakeLeaf("f", 100, 20)
	}
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	root := testutil.NewFakeContainer("root",
		testutil.NewFakeLeaf("a", 100, 150),
		testutil.NewFakeLeaf("b", 100, 150),
	)
	res := print.RenderDocument(root, spec, print.Options{Footer: sometimes})
	// Content space 180: a takes page 1, b page 2; the nil first-sheet
	// footer is skipped without panic.
	if len(res.Images) != 2 {
		t.Fatalf("pages = %d, want 2", len(res.Images))
	}
}
