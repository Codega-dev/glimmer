package mainwindow

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// themeColorProbe paints theme.Active().Tokens.Primary through DrawCachedSelf,
// so like a real widget it keeps the old theme's color in its cached surface
// until something marks it for repaint.
type themeColorProbe struct {
	*core.BaseWidget
	painted color.RGBA
}

func newThemeColorProbe(id string) *themeColorProbe {
	w := &themeColorProbe{BaseWidget: core.NewBaseWidget(id)}
	w.SetSelf(w)
	return w
}

func (w *themeColorProbe) Draw(s canvas.Surface) {
	w.DrawCachedSelf(s, func(layer canvas.Surface) {
		w.painted = theme.Active().Tokens.Primary
		layer.FillRect(image.Rect(0, 0, w.Bounds().W, w.Bounds().H), w.painted)
	})
}

// probePage is a StackedWidget page holding the probe as a child. Hiding the
// page zeroes the page widget's own bounds (marking the page for repaint), but
// the child probe's cached surface is only refreshed if the theme walk reaches
// the inactive page's whole subtree.
type probePage struct {
	*core.BaseWidget
	probe *themeColorProbe
}

func newProbePage(id string) *probePage {
	p := &probePage{BaseWidget: core.NewBaseWidget(id)}
	p.SetSelf(p)
	p.probe = newThemeColorProbe(id + "-probe")
	p.AddChild(p.probe)
	return p
}

func (p *probePage) Layout(r render.Rect) {
	p.SetBounds(r)
	p.probe.SetBounds(r)
}

// themeProbeOverlay is a detached overlay (the shape Dialog.Show takes once it
// clears its parent and registers with overlay.PushOverlay). overlay.Widgets()
// returns it to invalidateTree, which is what covers dialogs and other overlays
// shown outside Root's tree.
type themeProbeOverlay struct {
	*themeColorProbe
}

func (o *themeProbeOverlay) DrawOverlay(s canvas.Surface) { o.Draw(s) }

func TestThemeChangeRepaintsHiddenPages(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	oldColor := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	newColor := color.RGBA{R: 0xaa, G: 0xbb, B: 0xcc, A: 0xff}
	backdrop := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: oldColor}})

	stack := inputs.NewStackedWidget("stack")
	page0 := newProbePage("page0")
	page1 := newProbePage("page1")
	stack.AddPage(page0)
	stack.AddPage(page1)

	m := NewMainWindow(stack)
	t.Cleanup(m.Close)

	// Paint page1 once so its probe has a cached surface in the old theme,
	// then switch to page0 so page1 is the hidden page.
	stack.Select(1)
	m.LayoutIfChanged(200, 100)
	m.DrawSurface(canvas.NewCPUSurface(200, 100))
	if page1.probe.painted != oldColor {
		t.Fatalf("initial paint = %v, want old theme %v", page1.probe.painted, oldColor)
	}
	stack.Select(0)
	m.LayoutIfChanged(200, 100)
	m.DrawSurface(canvas.NewCPUSurface(200, 100))
	if page1.probe.NeedsRepaint() {
		t.Fatal("precondition: hidden probe still marked for repaint after its page was hidden")
	}

	// A dialog or other overlay shown outside Root's tree is detached from its
	// parent and registered via overlay.PushOverlay; overlay.Widgets() returns
	// it, and invalidateTree repaints those overlays too.
	overlayProbe := &themeProbeOverlay{themeColorProbe: newThemeColorProbe("overlay-probe")}
	overlayProbe.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 40})
	overlayProbe.Draw(canvas.NewCPUSurface(200, 100))
	if overlayProbe.painted != oldColor || overlayProbe.NeedsRepaint() {
		t.Fatal("precondition: overlay probe not painted cleanly in old theme")
	}
	overlay.PushOverlay(overlayProbe)
	t.Cleanup(func() { overlay.PopOverlay(overlayProbe) })

	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{Primary: newColor}})

	if !page1.probe.NeedsRepaint() {
		t.Error("theme change did not mark a widget on a hidden StackedWidget page for repaint")
	}
	if !overlayProbe.NeedsRepaint() {
		t.Error("theme change did not mark a detached overlay/dialog widget for repaint")
	}

	// Select the hidden page: its first paint after the theme switch must use
	// the new theme's color, not the stale cached surface.
	stack.Select(1)
	m.LayoutIfChanged(200, 100)
	screen := canvas.NewCPUSurface(200, 100)
	screen.FillRect(image.Rect(0, 0, 200, 100), backdrop)
	m.DrawSurface(screen)

	if page1.probe.painted != newColor {
		t.Fatalf("hidden page probe painted %v after theme switch, want %v", page1.probe.painted, newColor)
	}
	if got := screen.Image().RGBAAt(5, 5); got != newColor {
		t.Fatalf("screen pixel at (5,5) = %v, want new theme color %v", got, newColor)
	}
	if overlayProbe.painted != newColor {
		t.Errorf("detached overlay probe painted %v after theme switch, want %v", overlayProbe.painted, newColor)
	}
}
