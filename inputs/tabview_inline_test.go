package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
)

func inlineTabs(t *testing.T, short, tall int) *TabView {
	t.Helper()
	tv := NewTabView("tv")
	for _, p := range []struct {
		name string
		h    int
	}{{"Short", short}, {"Tall", tall}} {
		page := NewContainer(p.name)
		catalog.ApplyVariant(page, "Container", "Plain")
		page.SetMinSize(0, p.h)
		tv.AddTab(p.name, page)
	}
	catalog.ApplyVariant(tv, "TabView", "Inline")
	return tv
}

// An Inline TabView is as tall as its open tab, before and after a switch; a
// Standard one keeps room for the tallest.
func TestTabViewInlineHeightFollowsOpenTab(t *testing.T) {
	setTestTheme(t)
	tv := inlineTabs(t, 40, 400)
	c := render.Constraints{MaxW: 600}
	head := tv.StripHeight + tv.inlineGap()
	if got := tv.Measure(c).H; got != head+40 {
		t.Errorf("short tab open: height %d, want %d", got, head+40)
	}
	tv.Select(1)
	if got := tv.Measure(c).H; got != head+400 {
		t.Errorf("tall tab open: height %d, want %d", got, head+400)
	}
	tv.Select(0)
	tv.Layout(render.Rect{W: 600, H: tv.Measure(c).H})
	if b := tv.Stack().ActivePage().Bounds(); b.Y != head || b.H != 40 {
		t.Errorf("open page at %v, want y %d height 40", b, head)
	}
	tv.Inline = false
	if got := tv.Measure(c).H; got < tv.StripHeight+400 {
		t.Errorf("Standard height %d, want room for the tallest tab", got)
	}
}

// What an Inline TabView sits on shows through under its page.
func TestTabViewInlinePaintsNoSurface(t *testing.T) {
	setTestTheme(t)
	tv := inlineTabs(t, 100, 100)
	tv.Layout(render.Rect{W: 600, H: tv.Measure(render.Constraints{MaxW: 600}).H})
	behind := color.RGBA{R: 10, G: 200, B: 30, A: 255}
	surf := canvas.NewCPUSurface(600, 200)
	surf.FillRect(surf.Bounds(), behind)
	tv.Draw(surf)
	for _, y := range []int{tv.StripHeight + 2, tv.StripHeight + 60} {
		if got := surf.Image().RGBAAt(300, y); got != behind {
			t.Errorf("pixel at y %d = %v, want the page behind it %v", y, got, behind)
		}
	}
}
