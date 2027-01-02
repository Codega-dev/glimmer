package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// A multiline TextInput wraps at its width: a long typed line reflows into
// painted rows instead of running past the field edge (where the
// bounds-sized paint layer clips it invisible). These tests pin the wrap
// model and every geometry path that routes through it; single-line fields
// keep the grow-with-text behaviour exactly.

// TestTextInput_MultilineWrapsLongLine is the reported bug in miniature: one
// unbroken line laid out narrow paints as several rows, and the field's
// reserved height follows the painted rows.
func TestTextInput_MultilineWrapsLongLine(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 300})
	ti.SetText(strings.Repeat("x", 200))

	st := ti.themedStyle()
	lines := ti.wrapLines(st, ti.wrapContentWidth(st, 200))
	if len(lines) < 2 {
		t.Fatalf("200-char line at width 200 wrapped to %d rows, want several", len(lines))
	}
	if got := ti.visibleRows(); got != len(lines) {
		t.Errorf("visibleRows = %d, want the %d painted rows", got, len(lines))
	}
	short := NewTextInput("short")
	short.Multiline = true
	hShort := short.Measure(render.Constraints{MaxW: 200}).H
	hLong := ti.Measure(render.Constraints{MaxW: 200}).H
	if hLong <= hShort {
		t.Errorf("wrapped Measure H = %d, want growth past single-row %d", hLong, hShort)
	}
}

// TestTextInput_MultilineWidthDoesNotGrowWithText pins the other half of the
// fix: wrapping replaces horizontal growth, so a long line never widens the
// field past its default width when the parent offers room.
func TestTextInput_MultilineWidthDoesNotGrowWithText(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText(strings.Repeat("word ", 100))
	if got := ti.Measure(render.Constraints{MaxW: 2000}).W; got != textInputDefaultWidth {
		t.Errorf("multiline Measure W = %d, want default %d (wrap, don't widen)", got, textInputDefaultWidth)
	}
}

// TestTextInput_SingleLineNeverWraps guards the unchanged path: a long
// single line still sizes to content and still counts one row.
func TestTextInput_SingleLineNeverWraps(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetText(strings.Repeat("word ", 100))
	if got := ti.Measure(render.Constraints{MaxW: 2000}).W; got <= textInputDefaultWidth {
		t.Errorf("single-line Measure W = %d, want growth past default %d", got, textInputDefaultWidth)
	}
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 60})
	if got := ti.visibleRows(); got != 1 {
		t.Errorf("single-line visibleRows = %d, want 1 (never wraps)", got)
	}
}

// TestTextInput_WrapCaretUpDown steps the caret across a soft break: Down
// from the first painted row lands in the second, and Up returns to the
// start it left from.
func TestTextInput_WrapCaretUpDown(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 300})
	ti.SetText(strings.Repeat("word ", 40))

	st := ti.themedStyle()
	if n := len(ti.wrapLines(st, ti.wrapContentWidth(st, 200))); n < 2 {
		t.Fatalf("test line wraps to %d rows, need at least 2", n)
	}
	ti.SetSelection(0, 0)
	ti.handleKey(&core.KeyEvent{Key: core.KeyArrowDown})
	if ti.caretPos <= 0 {
		t.Fatalf("Down from 0 left caret at %d, want into the second row", ti.caretPos)
	}
	total := len([]rune(ti.displayText()))
	if got := wrapLineOf(ti.wrapLinesNow(st), total, ti.caretPos); got != 1 {
		t.Fatalf("Down landed on row %d, want row 1", got)
	}
	downPos := ti.caretPos
	ti.handleKey(&core.KeyEvent{Key: core.KeyArrowUp})
	if got := wrapLineOf(ti.wrapLinesNow(st), total, ti.caretPos); got != 0 {
		t.Fatalf("Up landed on row %d, want row 0", got)
	}
	_ = downPos
}

// TestTextInput_WrapHomeEnd pins Home/End to painted-row boundaries: from
// inside the second painted row Home lands at its start and End just past
// its last visible glyph.
func TestTextInput_WrapHomeEnd(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 300})
	ti.SetText(strings.Repeat("word ", 40))

	st := ti.themedStyle()
	lines := ti.wrapLinesNow(st)
	if len(lines) < 2 {
		t.Fatalf("test line wraps to %d rows, need at least 2", len(lines))
	}
	mid := lines[1].start + 1
	if mid >= lines[1].start+len([]rune(lines[1].text)) {
		t.Fatalf("second row too short for a mid-row caret")
	}
	ti.SetSelection(mid, mid)
	ti.handleKey(&core.KeyEvent{Key: core.KeyHome})
	if ti.caretPos != lines[1].start {
		t.Errorf("Home = %d, want second-row start %d", ti.caretPos, lines[1].start)
	}
	ti.SetSelection(mid, mid)
	ti.handleKey(&core.KeyEvent{Key: core.KeyEnd})
	wantEnd := lines[1].start + len([]rune(lines[1].text))
	if ti.caretPos != wantEnd {
		t.Errorf("End = %d, want second-row end %d", ti.caretPos, wantEnd)
	}
}

// TestTextInput_WrapLineStartEndFallback keeps the logical model before
// first layout (no width to wrap at): the same expectations the single-line
// LineStartEnd test pins, through a multiline field.
func TestTextInput_WrapLineStartEndFallback(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("abc\ndefg\nhi")
	if got := ti.lineStart(5); got != 4 {
		t.Errorf("pre-layout lineStart(5) = %d, want 4", got)
	}
	if got := ti.lineEnd(5); got != 8 {
		t.Errorf("pre-layout lineEnd(5) = %d, want 8", got)
	}
}

// TestTextInput_WrapClickMapsToPaintedRow clicks the second painted row and
// expects a caret inside it — the mouse path through the same wrap model.
func TestTextInput_WrapClickMapsToPaintedRow(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 300})
	ti.SetText(strings.Repeat("word ", 40))

	st := ti.themedStyle()
	if n := len(ti.wrapLinesNow(st)); n < 2 {
		t.Fatalf("test line wraps to %d rows, need at least 2", n)
	}
	left, _ := ti.textContentBounds(st)
	bodyTop := ti.Bounds().Y + ti.valueBox(st).Y + ti.valuePadTop(st)
	x := ti.Bounds().X + left + 2
	y := bodyTop + render.UITextHeight + 2 // second painted row
	got := ti.caretFromXY(x, y)
	total := len([]rune(ti.displayText()))
	if row := wrapLineOf(ti.wrapLinesNow(st), total, got); row != 1 {
		t.Errorf("click on second row gave caret %d (row %d), want row 1", got, row)
	}
}

// TestTextInput_WrapScrollKeepsCaretVisible caps the reserved height at
// MaxRows and scrolls the painted window so the caret stays inside it.
func TestTextInput_WrapScrollKeepsCaretVisible(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.MaxRows = 2
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 300})
	ti.SetText(strings.Repeat("word ", 60))

	st := ti.themedStyle()
	total := len(ti.wrapLines(st, ti.wrapContentWidth(st, 200)))
	if total <= 2 {
		t.Fatalf("test line wraps to %d rows, need more than MaxRows=2", total)
	}
	if got := ti.visibleRows(); got != 2 {
		t.Errorf("visibleRows = %d, want MaxRows cap 2", got)
	}
	runes := []rune(ti.text)
	ti.SetSelection(len(runes), len(runes))
	ti.revealCaretLine()
	if want := total - 2; ti.scrollLine != want {
		t.Errorf("scrollLine = %d, want %d (caret row %d in a 2-row window)", ti.scrollLine, want, total-1)
	}
	// The click map accounts for the scrolled window: the top painted row
	// is a late row, not row zero.
	left, _ := ti.textContentBounds(st)
	bodyTop := ti.Bounds().Y + ti.valueBox(st).Y + ti.valuePadTop(st)
	got := ti.caretFromXY(ti.Bounds().X+left+2, bodyTop+2)
	if row := wrapLineOf(ti.wrapLinesNow(st), len(runes), got); row != ti.scrollLine {
		t.Errorf("click on top visible row gave row %d, want scrolled row %d", row, ti.scrollLine)
	}
}

// TestChat_ComposerGrowsWithWrappedInput is the cross-component regression
// for the reported bug (Chat + TextInput): typing a long line wraps the
// composer input, the composer grows to show it, and clearing the input
// after a send shrinks it back.
func TestChat_ComposerGrowsWithWrappedInput(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	h0 := c.composerBox.Bounds().H
	if h0 <= 0 {
		t.Fatalf("composer laid out at height %d", h0)
	}

	c.input.SetText(strings.Repeat("word ", 100))
	if rows := c.input.visibleRows(); rows < 2 {
		t.Fatalf("long composer line paints %d rows, want wrapping (>1)", rows)
	}
	h1 := c.composerBox.Bounds().H
	if h1 <= h0 {
		t.Errorf("composer height %d after wrap, want growth past %d", h1, h0)
	}
	if th := c.transcript.Bounds().H; th <= 0 {
		t.Errorf("transcript height %d after composer growth, want to stay visible", th)
	}

	c.input.SetText("")
	if h2 := c.composerBox.Bounds().H; h2 != h0 {
		t.Errorf("composer height %d after clear, want shrink back to %d", h2, h0)
	}
}
