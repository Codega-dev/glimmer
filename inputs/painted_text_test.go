package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func TestLabelReportsItsText(t *testing.T) {
	installLookTheme(t, false)
	l := NewLabel("l", "Status")
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	runs := l.PaintedText()
	if len(runs) != 1 {
		t.Fatalf("runs = %d, want 1", len(runs))
	}
	r := runs[0]
	if r.Text != "Status" || r.Box != l.Bounds() {
		t.Fatalf("run = %+v, bounds %+v", r, l.Bounds())
	}
	if want := l.Measure(render.Constraints{MaxW: 1 << 20, MaxH: 1 << 20}).W; r.NaturalW != want {
		t.Fatalf("NaturalW = %d, want %d", r.NaturalW, want)
	}
	if r.Color != l.ResolvedTextColor() {
		t.Fatalf("Color = %v, want %v", r.Color, l.ResolvedTextColor())
	}
	testutil.AssertRunsInked(t, l)
}

func TestBlankLabelReportsNothing(t *testing.T) {
	installLookTheme(t, false)
	l := NewLabel("l", "   ")
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 20})
	if runs := l.PaintedText(); runs != nil {
		t.Fatalf("blank label reported %+v", runs)
	}
}

func TestButtonReportsTextAndFill(t *testing.T) {
	installLookTheme(t, false)
	tk := theme.Active().Tokens
	filled := NewButton("f", "Save")
	filled.Variant = theme.ButtonFilled
	filled.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})
	runs := filled.PaintedText()
	if len(runs) != 1 || runs[0].Text != "Save" {
		t.Fatalf("filled runs = %+v", runs)
	}
	if runs[0].Fill != tk.Primary {
		t.Fatalf("Fill = %v, want Primary %v", runs[0].Fill, tk.Primary)
	}
	if runs[0].Color != tk.OnPrimary {
		t.Fatalf("Color = %v, want OnPrimary %v", runs[0].Color, tk.OnPrimary)
	}
	testutil.AssertRunsInked(t, filled)

	text := NewButton("t", "Save")
	text.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})
	runs = text.PaintedText()
	if len(runs) != 1 || runs[0].Fill != (color.RGBA{}) {
		t.Fatalf("text button runs = %+v, want one run with zero Fill", runs)
	}
	testutil.AssertRunsInked(t, text)
}

func TestLoadingButtonReportsNothing(t *testing.T) {
	installLookTheme(t, false)
	b := NewButton("b", "Save")
	b.SetLoading(true)
	b.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})
	if runs := b.PaintedText(); runs != nil {
		t.Fatalf("loading button reported %+v", runs)
	}
}

func TestChipAndLinkInherit(t *testing.T) {
	installLookTheme(t, false)
	c := NewChip("c", "Tag")
	c.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 32})
	if runs := c.PaintedText(); len(runs) != 1 || runs[0].Text != "Tag" {
		t.Fatalf("chip runs = %+v", runs)
	}
	l := NewLink("l", "Docs")
	l.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 20})
	if runs := l.PaintedText(); len(runs) != 1 || runs[0].Text != "Docs" {
		t.Fatalf("link runs = %+v", runs)
	}
}

func TestNarrowButtonReportsShortBox(t *testing.T) {
	installLookTheme(t, false)
	b := NewButton("b", "Configure")
	b.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	runs := b.PaintedText()
	if len(runs) != 1 {
		t.Fatalf("runs = %+v", runs)
	}
	if runs[0].NaturalW <= runs[0].Box.W {
		t.Fatalf("NaturalW %d <= Box.W %d", runs[0].NaturalW, runs[0].Box.W)
	}
}

// boxInside reports whether box lies wholly inside bounds.
func boxInside(box, bounds render.Rect) bool {
	return box.W > 0 && box.H > 0 && box.X >= bounds.X && box.Y >= bounds.Y &&
		box.Right() <= bounds.Right() && box.Y+box.H <= bounds.Y+bounds.H
}
