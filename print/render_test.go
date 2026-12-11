package print_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestLayoutAndDrawPage(t *testing.T) {
	spec := print.A4()
	pages := print.Paginate([]core.Widget{
		testutil.NewFakeLeaf("a", 100, 60),
		testutil.NewFakeLeaf("b", 100, 60),
	}, nil, spec.ContentW(), spec.ContentH())
	if len(pages) != 1 {
		t.Fatalf("pages = %d, want 1", len(pages))
	}
	print.LayoutPage(pages[0], spec.Margin.Left, spec.Margin.Top)
	a, b := pages[0].Items[0].Widget, pages[0].Items[1].Widget
	if a.Bounds() != (render.Rect{X: 48, Y: 48, W: 100, H: 60}) {
		t.Errorf("a bounds = %v, want origin at margins", a.Bounds())
	}
	if b.Bounds() != (render.Rect{X: 48, Y: 108, W: 100, H: 60}) {
		t.Errorf("b bounds = %v, want stacked below a", b.Bounds())
	}

	// Drawing a laid-out page onto a page-sized surface must not panic;
	// a nil surface is a no-op.
	s := canvas.NewCPUSurface(spec.PageW, spec.PageH)
	s.FillRect(image.Rect(0, 0, spec.PageW, spec.PageH), color.White)
	print.DrawPage(s, pages[0])
	print.DrawPage(nil, pages[0])
}
