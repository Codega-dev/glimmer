package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestLabelWrapHardBreakAddsLine(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	one := NewLabel("one", "single line")
	one.Wrap = true
	two := NewLabel("two", "first line\nsecond line")
	two.Wrap = true

	// Unbounded width: only the explicit '\n' splits, so two paragraphs are
	// twice as tall as one.
	wide := render.Constraints{MaxW: 1000, MaxH: 1000}
	h1 := one.Measure(wide).H
	h2 := two.Measure(wide).H
	if h2 <= h1 {
		t.Errorf("hard-break label height %d should exceed single-line %d", h2, h1)
	}
	if h2 < 2*render.UITextHeight {
		t.Errorf("two-line label height %d should be >= 2 line heights (%d)", h2, 2*render.UITextHeight)
	}
}

func TestLabelWrapToWidthGrowsHeight(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := NewLabel("w", "alpha bravo charlie delta echo foxtrot")
	l.Wrap = true

	wide := l.Measure(render.Constraints{MaxW: 1000, MaxH: 1000})
	narrow := l.Measure(render.Constraints{MaxW: 80, MaxH: 1000})

	if narrow.H <= wide.H {
		t.Errorf("wrapping to width 80 should add lines: narrow.H=%d, wide.H=%d", narrow.H, wide.H)
	}
	if narrow.W > 80 {
		t.Errorf("wrapped width %d should be clamped to the 80px constraint", narrow.W)
	}
	if wide.H != render.UITextHeight {
		t.Errorf("unbounded single-line height = %d, want one line (%d)", wide.H, render.UITextHeight)
	}
}

// TestLabel_WrapEditLines_PreservesRunesAndOffsets covers the editing wrap:
// it must keep every rune (no whitespace collapse) and report each line's
// start offset, so the caret can resolve to an exact column. A hard '\n' plus
// a soft width break are exercised together.
func TestLabel_WrapEditLines_PreservesRunesAndOffsets(t *testing.T) {
	l := NewLabel("l", "")
	l.editBuf = []rune("alpha bravo\ncharlie")
	// measure = 1 unit per rune; width 7 forces "alpha bravo" to wrap after
	// "alpha" (6 incl. trailing space candidate) onto two lines.
	measure := func(s string) int { return len([]rune(s)) }
	lines, starts := l.wrapEditLines(7, measure, nil)

	wantLines := []string{"alpha", "bravo", "charlie"}
	if len(lines) != len(wantLines) {
		t.Fatalf("lines = %q, want %q", lines, wantLines)
	}
	for i := range wantLines {
		if lines[i] != wantLines[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], wantLines[i])
		}
	}
	// "alpha"=0, "bravo" after the consumed space ="alpha "(6), "charlie" after
	// the '\n' at 11 → 12.
	wantStarts := []int{0, 6, 12}
	for i := range wantStarts {
		if starts[i] != wantStarts[i] {
			t.Errorf("start %d = %d, want %d", i, starts[i], wantStarts[i])
		}
	}
}

// TestLabel_CaretLineCol covers the cursor→(line,col) mapping, including a
// caret parked at a soft break (end of the upper line) and the trailing
// position (end of the last line).
func TestLabel_CaretLineCol(t *testing.T) {
	starts := []int{0, 6, 12}
	lines := []string{"alpha", "bravo", "charlie"}
	cases := []struct {
		cursor   int
		wantLine int
		wantCol  int
	}{
		{0, 0, 0},  // start
		{3, 0, 3},  // mid first line
		{5, 0, 5},  // end of "alpha" (before the consumed space)
		{6, 1, 0},  // start of "bravo"
		{12, 2, 0}, // start of "charlie" (after '\n')
		{19, 2, 7}, // end of buffer
	}
	for _, c := range cases {
		gotLine, gotCol := caretLineCol(starts, lines, c.cursor)
		if gotLine != c.wantLine || gotCol != c.wantCol {
			t.Errorf("caretLineCol(cursor=%d) = (%d,%d), want (%d,%d)",
				c.cursor, gotLine, gotCol, c.wantLine, c.wantCol)
		}
	}
}

// TestLabel_WrapEditing_GrowsHeightWhileEditing is the regression for the
// reported "no cursor when wrapping/multi-line": a wrapping label keeps its
// multi-line height during editing instead of collapsing to one line (which
// is what pinned the caret off-screen at the right edge).
func TestLabel_WrapEditing_GrowsHeightWhileEditing(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := NewLabel("w", "alpha bravo charlie delta echo foxtrot")
	l.Wrap = true
	l.SetEditable(true)
	cons := render.Constraints{MaxW: 80, MaxH: 1000}
	before := l.Measure(cons).H

	l.BeginEdit()
	during := l.Measure(cons).H
	if during < before {
		t.Errorf("editing height %d collapsed below the wrapped height %d", during, before)
	}
	if during < 2*render.UITextHeight {
		t.Errorf("editing height %d should stay multi-line (>= %d)", during, 2*render.UITextHeight)
	}
}

func TestLabelNoWrapIgnoresNewline(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	// Without Wrap, the label stays single-line (legacy behaviour): height is
	// one line regardless of the embedded newline.
	l := NewLabel("nw", "first\nsecond")
	if h := l.Measure(render.Constraints{MaxW: 1000, MaxH: 1000}).H; h != render.UITextHeight {
		t.Errorf("non-wrapping label height = %d, want one line (%d)", h, render.UITextHeight)
	}
}

// TestLabel_NoWrapCollapsesNewlines is the regression for multi-line cell
// values overstriking themselves in a Tree: a non-wrapping label must never
// hand a string with embedded breaks to the draw/measure paths (ebiten's
// text.Draw paints every '\n' line at the same baseline with zero
// LineSpacing). The collapsed form is the first line plus an ellipsis.
func TestLabel_NoWrapCollapsesNewlines(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	cases := []struct {
		name string
		text string
		want string
	}{
		{"lf", "first line\nsecond line", "first line…"},
		{"crlf", "first line\r\nsecond line", "first line…"},
		{"trailing-only", "just one line\n", "just one line"},
		{"plain", "no breaks here", "no breaks here"},
		{"leading", "\nbody", "…"},
	}
	for _, c := range cases {
		l := NewLabel(c.name, c.text)
		if got := l.displayText(); got != c.want {
			t.Errorf("%s: displayText() = %q, want %q", c.name, got, c.want)
		}
	}

	// Wrap mode keeps the raw text: drawWrapped/wrapLines honour hard breaks
	// themselves, so collapsing there would eat real lines.
	w := NewLabel("wrapped", "first line\nsecond line")
	w.Wrap = true
	if got := w.displayText(); got != "first line\nsecond line" {
		t.Errorf("wrapping label displayText() = %q, want raw text", got)
	}
}
