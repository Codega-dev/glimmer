package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// hugStack lays a single widget out in a 600-by-200 vertical stack with no
// container padding, so a hug-width child sits at the container's own X.
func hugStack(t *testing.T, w core.Widget) *Container {
	t.Helper()
	c := NewContainer("stack")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.AddChild(w)
	c.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	return c
}

// TestButtonKeepsLabelWidthInAStack: a Filled button without FullWidth keeps
// its label's width and sits at the leading edge of a vertical stack.
func TestButtonKeepsLabelWidthInAStack(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Save")
	b.SetVariant(theme.ButtonFilled)
	c := hugStack(t, b)
	want := b.Measure(render.Constraints{}).W
	if got := b.Bounds().W; got != want {
		t.Errorf("button width = %d, want unconstrained measure %d", got, want)
	}
	if got := b.Bounds().X; got != c.Bounds().X {
		t.Errorf("button X = %d, want container X %d", got, c.Bounds().X)
	}
}

// TestFullWidthButtonSpansTheStack: the same button with FullWidth spans the
// stack.
func TestFullWidthButtonSpansTheStack(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Save")
	b.SetVariant(theme.ButtonFilled)
	b.SetFullWidth(true)
	hugStack(t, b)
	if got := b.Bounds().W; got != 600 {
		t.Errorf("FullWidth button width = %d, want 600", got)
	}
	if got := b.Bounds().X; got != 0 {
		t.Errorf("FullWidth button X = %d, want 0", got)
	}
}

// TestOwnerMaxWidthWins: an owner's own SetMaxSize cap beats the hug width.
func TestOwnerMaxWidthWins(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "Save")
	b.SetVariant(theme.ButtonFilled)
	b.SetMaxSize(300, 0)
	hugStack(t, b)
	if got := b.Bounds().W; got != 300 {
		t.Errorf("button width = %d, want owner max 300", got)
	}
}

// TestChipAndGroupedButtonsUnchanged: a Chip and a ButtonGroup in the same
// stack keep their pre-change bounds (chips and groups size themselves).
func TestChipAndGroupedButtonsUnchanged(t *testing.T) {
	applyDefaultTheme(t)
	c := NewContainer("stack")
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(0))
	ch := NewChip("c", "Beta")
	c.AddChild(ch)
	g := NewButtonGroup("g", theme.ButtonText)
	g.AddButton("a", "One")
	g.AddButton("b", "Two")
	c.AddChild(g)
	c.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	if got, want := ch.Bounds(), (render.Rect{X: 0, Y: 0, W: 600, H: 32}); got != want {
		t.Errorf("chip bounds = %+v, want %+v", got, want)
	}
	if got, want := g.Bounds(), (render.Rect{X: 0, Y: 32, W: 600, H: 40}); got != want {
		t.Errorf("group bounds = %+v, want %+v", got, want)
	}
	// "One" and "Two" set 46 px wide at go-text/typesetting v0.3.0 and 47 at
	// v0.3.5 (internal/typesetting).
	mw := typesetting.Pick(map[string]int{"v0.3.0": 46, "v0.3.5": 47})
	if got, want := g.Button(0).Bounds(), (render.Rect{X: 0, Y: 32, W: mw, H: 40}); got != want {
		t.Errorf("member 0 bounds = %+v, want %+v", got, want)
	}
	if got, want := g.Button(1).Bounds(), (render.Rect{X: mw, Y: 32, W: mw, H: 40}); got != want {
		t.Errorf("member 1 bounds = %+v, want %+v", got, want)
	}
}

// TestButtonGrowsWhenLabelGrowsAfterLayout: the hug cap follows the content.
// A button measured small that later gains a longer label (or a start icon)
// re-measures unconstrained and widens on the next layout instead of staying
// truncated at its old width.
func TestButtonGrowsWhenLabelGrowsAfterLayout(t *testing.T) {
	chipAlignTheme(t)
	b := NewButton("b", "OK")
	b.SetVariant(theme.ButtonFilled)
	c := hugStack(t, b)
	first := b.Bounds().W
	if first <= 0 {
		t.Fatalf("initial button width = %d, want positive", first)
	}
	b.SetText("Save all the changes now please")
	c.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	if want := b.Measure(render.Constraints{}).W; b.Bounds().W != want {
		t.Errorf("after SetText: button width = %d, want unconstrained measure %d", b.Bounds().W, want)
	}
	if got := b.Bounds().W; got <= first {
		t.Errorf("after SetText: button width = %d, want wider than initial %d", got, first)
	}
	wide := b.Bounds().W
	b.SetStartIcon("search")
	c.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	if got := b.Bounds().W; got <= wide {
		t.Errorf("after SetStartIcon: button width = %d, want wider than %d", got, wide)
	}
}
