package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestLabel_VariantTextIsSelectable is the regression for "text style widgets
// can't be selected." A Label rendered in a text style variant (a uniform
// TextAttr) must support read-only selection: a press-drag across the first
// few glyphs selects them, and SelectedText returns that slice. Before the
// fix, selection was hard-gated off for any variant label (the geometry used
// the default UI face), so the drag never started.
func TestLabel_VariantTextIsSelectable(t *testing.T) {
	l := NewLabel("l", "Hello World")
	// Variant face distinct from the default UI face (2× em) so a UI-face
	// mapping would land on the wrong glyph.
	l.TextAttr = &render.TextAttr{Proportional: true, Family: render.FamilySans, FontSize: 26}
	l.SetSelectable(true)
	l.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 40})

	if l.OnMouseDown == nil || l.OnMouseMove == nil {
		t.Fatal("SetSelectable should wire the selection mouse handlers")
	}

	vis, localX := l.textLayout()
	offs := render.RichTextCaretOffsets(vis, render.EnsureAttrDefaults(*l.TextAttr))
	const n = 5 // "Hello"
	startX := l.Bounds().X + localX + offs[0]
	endX := l.Bounds().X + localX + offs[n]

	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: startX, Y: 20}})
	l.OnMouseMove(&core.MouseMoveEvent{
		Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft),
		Pos:     render.Point{X: endX, Y: 20},
	})

	if got, want := l.SelectedText(), "Hello"; got != want {
		t.Errorf("SelectedText() = %q, want %q (variant label not selectable, or wrong face used)", got, want)
	}
}

// TestLabel_IconAboveStaysUnselectable guards the one intentional exclusion:
// stacked-icon (nav-cell) labels have no single text row to drag across, so
// SetSelectable must not start a selection drag on them.
func TestLabel_IconAboveStaysUnselectable(t *testing.T) {
	l := NewLabel("l", "Home")
	l.IconAbove = true
	l.IconName = "home"
	l.SetSelectable(true)
	l.SetBounds(render.Rect{X: 0, Y: 0, W: 80, H: 56})

	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 40, Y: 40}})
	l.OnMouseMove(&core.MouseMoveEvent{
		Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft),
		Pos:     render.Point{X: 60, Y: 40},
	})
	if got := l.SelectedText(); got != "" {
		t.Errorf("IconAbove label should not be selectable, got SelectedText=%q", got)
	}
}
