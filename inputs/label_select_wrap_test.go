package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// wrappedLabel builds a laid-out, selectable, wrapping label narrow enough to
// break onto several lines, and returns it with the lines it paints and their
// rune offsets into the source text.
func wrappedLabel(t *testing.T, text string) (*Label, []string, []int) {
	t.Helper()
	l := NewLabel("wrapsel", text)
	l.Wrap = true
	l.SetSelectable(true)

	// Wrap at roughly a third of the natural width so several lines are forced
	// without depending on the exact face metrics.
	w := render.MeasureUITextWidth(text)/3 + 1
	sz := l.Measure(render.Constraints{MaxW: w, MaxH: 1000})
	// Offset the origin so a bug that forgets to subtract Bounds().X/Y shows up.
	l.Layout(render.Rect{X: 17, Y: 29, W: w, H: sz.H})

	st := l.themedStyle()
	_, measure, offsets := l.lineMetrics()
	lines, starts := l.wrapDisplayLines(l.wrapInnerW(st), measure, offsets)
	if len(lines) < 3 {
		t.Fatalf("want a label wrapped onto >= 3 lines, got %q", lines)
	}
	return l, lines, starts
}

// lineOrigin returns the absolute (x, y) of the left edge of display line i.
func lineOrigin(l *Label, lines []string, i int) (int, int) {
	st := l.themedStyle()
	lineH, measure, _ := l.lineMetrics()
	x := l.Bounds().X + l.wrapLineX(lines[i], st, l.wrapInnerW(st), measure)
	y := l.Bounds().Y + st.Padding.Top + i*lineH + lineH/2
	return x, y
}

// TestLabel_WrappedSelection_MapsClickToItsOwnLine is the regression for
// "I tried selecting this text so I could copy it": a wrapping label's click
// mapping ignored Y entirely, so every line resolved against the first one and
// a drag selected the wrong runes (and painted no highlight at all).
func TestLabel_WrappedSelection_MapsClickToItsOwnLine(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	l, lines, starts := wrappedLabel(t, "No LLM endpoint configured — set llmEndpoint and llmModel in the settings file")

	for i := range lines {
		x, y := lineOrigin(l, lines, i)
		if got := l.caretFromAbsPoint(x, y); got != starts[i] {
			t.Errorf("click at the start of line %d (%q) → rune %d, want %d",
				i, lines[i], got, starts[i])
		}
	}
}

// TestLabel_WrappedSelection_DragCopiesSpannedText drags from the start of the
// first line to the end of the last and copies: the clipboard must hold the
// text the user dragged across, breaks and all.
func TestLabel_WrappedSelection_DragCopiesSpannedText(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	const text = "No LLM endpoint configured — set llmEndpoint and llmModel in the settings file"
	l, lines, _ := wrappedLabel(t, text)

	x0, y0 := lineOrigin(l, lines, 0)
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x0, Y: y0}})

	last := len(lines) - 1
	_, yLast := lineOrigin(l, lines, last)
	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: l.Bounds().Right() + 100, Y: yLast},
		Buttons: core.MouseButtonMask(1),
	})
	l.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft})

	got := l.SelectedText()
	if got != text {
		t.Errorf("drag across every line selected %q, want the whole text %q", got, text)
	}
	l.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	if copied, _ := stub.Get(); copied != text {
		t.Errorf("clipboard = %q, want %q", copied, text)
	}
}

// TestLabel_WrappedSelection_PartialLineSelection covers a drag that stops
// mid-document: the selection must end on the line the pointer is over, not
// run to the end of the text.
func TestLabel_WrappedSelection_PartialLineSelection(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	const text = "alpha bravo charlie delta echo foxtrot golf hotel india juliett"
	l, lines, starts := wrappedLabel(t, text)

	x0, y0 := lineOrigin(l, lines, 0)
	l.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x0, Y: y0}})

	// Drag to the far right of line 1 → the selection ends at that line's end.
	_, y1 := lineOrigin(l, lines, 1)
	l.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: l.Bounds().Right() + 100, Y: y1},
		Buttons: core.MouseButtonMask(1),
	})

	got := l.SelectedText()
	wantEnd := starts[1] + len([]rune(lines[1]))
	want := string([]rune(text)[:wantEnd])
	if got != want {
		t.Errorf("drag ending on line 1 selected %q, want %q", got, want)
	}
	if strings.Contains(got, lines[2]) {
		t.Errorf("selection %q leaked into line 2 (%q)", got, lines[2])
	}
}

// TestLabel_WrappedSelection_CtrlASelectsWholeText verifies select-all covers
// every rune of a wrapping label, not just its first visual line.
func TestLabel_WrappedSelection_CtrlASelectsWholeText(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	const text = "alpha bravo charlie delta echo foxtrot golf hotel"
	l, _, _ := wrappedLabel(t, text)

	l.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	if got := l.SelectedText(); got != text {
		t.Errorf("Ctrl+A on a wrapping label selected %q, want the whole text", got)
	}
}

// TestLabel_WrapDisplayLines_OffsetsIndexSourceText pins the contract the
// selection depends on: each display line is the exact slice of the source
// text starting at its reported offset, so a (line, column) pair maps back to
// a rune index the user can copy.
func TestLabel_WrapDisplayLines_OffsetsIndexSourceText(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	const text = "alpha bravo\ncharlie delta echo"
	l := NewLabel("l", text)
	l.Wrap = true
	measure := func(s string) int { return len([]rune(s)) }
	lines, starts := l.wrapDisplayLines(13, measure, nil)

	runes := []rune(text)
	for i, ln := range lines {
		end := starts[i] + len([]rune(ln))
		if end > len(runes) {
			t.Fatalf("line %d ends at %d, past the %d-rune text", i, end, len(runes))
		}
		if got := string(runes[starts[i]:end]); got != ln {
			t.Errorf("line %d = %q but text[%d:%d] = %q", i, ln, starts[i], end, got)
		}
	}
}
