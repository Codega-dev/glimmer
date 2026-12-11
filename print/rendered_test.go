package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func TestRenderPages(t *testing.T) {
	theme.SetTheme(themes.Light())
	spec := print.A4()
	res := print.RenderPages(testutil.NewFakeContainer("rep",
		testutil.NewFakeLeaf("a", 100, 60),
		testutil.NewFakeLeaf("b", 100, 60),
	), spec, nil)
	if len(res.Images) != 1 {
		t.Fatalf("images = %d, want 1", len(res.Images))
	}
	img := res.Images[0]
	if img.Bounds().Dx() != spec.PageW || img.Bounds().Dy() != spec.PageH {
		t.Errorf("image = %v, want %dx%d", img.Bounds(), spec.PageW, spec.PageH)
	}
	if len(res.Overflow) != 0 {
		t.Errorf("overflow = %v, want none", res.Overflow)
	}
}

func TestRenderPagesNilAndDegenerate(t *testing.T) {
	theme.SetTheme(themes.Light())
	if res := print.RenderPages(nil, print.A4(), nil); len(res.Images) != 0 {
		t.Errorf("nil root images = %d, want 0", len(res.Images))
	}
	root := testutil.NewFakeLeaf("solo", 10, 10)
	if res := print.RenderPages(root, print.PageSpec{}, nil); len(res.Images) != 0 {
		t.Errorf("degenerate spec images = %d, want 0", len(res.Images))
	}
}

func TestRenderPagesReportsOverflow(t *testing.T) {
	theme.SetTheme(themes.Light())
	spec := print.A4()
	res := print.RenderPages(testutil.NewFakeContainer("rep",
		testutil.NewFakeLeaf("big", 100, spec.ContentH()+10),
	), spec, nil)
	if len(res.Images) != 1 {
		t.Fatalf("images = %d, want 1 (alone, not clipped)", len(res.Images))
	}
	if len(res.Overflow) != 1 || res.Overflow[0].ID != "big" || res.Overflow[0].Page != 1 {
		t.Errorf("overflow = %+v, want [{1 big ...}]", res.Overflow)
	}
}

func TestRenderPagesHonoursBuilder(t *testing.T) {
	theme.SetTheme(themes.Light())
	b := &builderBox{BaseWidget: core.NewBaseWidget("b")}
	res := print.RenderPages(b, print.A4(), nil)
	// The empty BuildPrint tree still paginates to one (blank) page — the
	// point is it renders the print tree without touching the screen tree.
	if len(res.Images) != 1 {
		t.Errorf("images = %d, want 1", len(res.Images))
	}
}
