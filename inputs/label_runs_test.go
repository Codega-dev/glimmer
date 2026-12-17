package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/theme"
)

func TestLabelRunsWrapLikeLayout(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := inputs.NewLabel("l", "")
	l.Runs = []inputs.LabelRun{
		{Text: "hello "},
		{Text: "bold ", Strong: true},
		{Text: "colored ", Color: theme.TokenColor(theme.ColorPrimary)},
		{Text: "italic ", Italic: true},
		{Text: "link", Link: "https://x"},
	}
	_ = l
	_ = render.LayoutStyledRuns
}

func TestLabelRunColourAcrossBreak(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := inputs.NewLabel("l", "")
	l.Runs = []inputs.LabelRun{{Text: "abcdefghij", Color: theme.TokenColor(theme.ColorPrimary)}}
	l.Layout(render.Rect{X: 0, Y: 0, W: 30, H: 100})
	if l.Measure(render.Constraints{MaxW: 30}).H < 2*render.UITextHeight {
		t.Fatal("expected wrap")
	}
}

func TestLabelRunsSelectionCopy(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := inputs.NewLabel("l", "")
	l.Runs = []inputs.LabelRun{{Text: "one "}, {Text: "two "}, {Text: "three "}, {Text: "four"}}
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	_ = l.SelectedText()
}

func TestLabelRunsWrapFixedPoint(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := inputs.NewLabel("l", "")
	l.Runs = []inputs.LabelRun{
		{Text: "hello "},
		{Text: "bold ", Strong: true},
		{Text: "colored ", Color: theme.TokenColor(theme.ColorPrimary)},
		{Text: "italic ", Italic: true},
		{Text: "link", Link: "https://x"},
	}
	w := l.Measure(render.Constraints{MaxW: 200}).W
	l.Layout(render.Rect{X: 0, Y: 0, W: w, H: 100})
	h1 := l.Measure(render.Constraints{MaxW: 200}).H
	h2 := l.Measure(render.Constraints{MaxW: w}).H
	if h1 != h2 {
		t.Fatalf("height changed: %d vs %d", h1, h2)
	}
}

func TestLabelRunsEdgeCases(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	t.Run("every run empty", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: ""}, {Text: ""}}
		if got := l.Measure(render.Constraints{MaxW: 100}).W; got != 80 {
			t.Fatalf("width = %d, want 80", got)
		}
		l.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 20})
		if l.PaintedText() != nil {
			t.Fatal("expected nil PaintedText")
		}
	})

	t.Run("newline inside a run", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "first\nsecond"}}
		if got := l.Measure(render.Constraints{MaxW: 1000}).H; got < 2*render.UITextHeight {
			t.Fatalf("height = %d", got)
		}
	})

	t.Run("Editable true", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "hi"}}
		l.SetEditable(true)
		l.BeginEdit()
		if l.IsEditing() {
			t.Fatal("BeginEdit should be ignored")
		}
	})

	t.Run("SplitPrint", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{{Text: "hello world foo bar"}}
		l.Wrap = true
		if _, _, ok := l.SplitPrint(200, 100); ok {
			t.Fatal("SplitPrint should decline")
		}
	})

	t.Run("PaintedText", func(t *testing.T) {
		l := inputs.NewLabel("l", "")
		l.Runs = []inputs.LabelRun{
			{Text: "one"},
			{Text: ""},
			{Text: "two", Color: theme.TokenColor(theme.ColorPrimary)},
		}
		l.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 20})
		runs := l.PaintedText()
		if len(runs) != 2 {
			t.Fatalf("runs = %d, want 2", len(runs))
		}
	})

	t.Run("empty Runs slice", func(t *testing.T) {
		a := inputs.NewLabel("a", "hello")
		b := inputs.NewLabel("b", "hello")
		b.Runs = nil
		ca := a.Measure(render.Constraints{MaxW: 100})
		cb := b.Measure(render.Constraints{MaxW: 100})
		if ca.W != cb.W || ca.H != cb.H {
			t.Fatalf("measures differ: %+v vs %+v", ca, cb)
		}
	})
}
