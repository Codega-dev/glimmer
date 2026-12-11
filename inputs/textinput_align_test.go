package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// caretFromX is a single-line convenience over caretFromXY, used only by
// tests that hit-test against the field's label row.
func (t *TextInput) caretFromX(absX int) int {
	return t.caretFromXY(absX, t.Bounds().Y+t.labelRow()+t.themedStyle().Padding.Top)
}

// TestTextInput_RightAlignCaretGeometry verifies the click-to-caret hit-test
// honours right alignment: the value sits at the field's right edge, so a click
// at the right lands at the end of the value and a click well to its left lands
// at the start. Left alignment (the default) is unchanged.
func TestTextInput_RightAlignCaretGeometry(t *testing.T) {
	mk := func(align TextAlign) *TextInput {
		ti := NewTextInput("t")
		ti.Align = align
		ti.SetText("12")
		ti.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 40}) // wide field, short value
		return ti
	}
	const n = 2 // len("12")

	rt := mk(TextAlignRight)
	if got := rt.caretFromX(rt.Bounds().X + rt.Bounds().W); got != n {
		t.Errorf("right-align, far-right click: caret=%d, want %d (end of value)", got, n)
	}
	// The value is pinned to the right, so a click well to its left is before
	// the first glyph → caret at the start. (Under left alignment this same
	// click would land mid-value.)
	if got := rt.caretFromX(rt.Bounds().X + 20); got != 0 {
		t.Errorf("right-align, left click: caret=%d, want 0 (value is far right)", got)
	}

	// Left alignment behaves as before: a click well to the right of the
	// short, left-pinned value lands at the end.
	lt := mk(TextAlignLeft)
	if got := lt.caretFromX(lt.Bounds().X + lt.Bounds().W - 20); got != n {
		t.Errorf("left-align, far-right click: caret=%d, want %d (value is far left)", got, n)
	}
}

// TestNumberInput_DefaultsToRightAlign locks in that a number field aligns its
// value to the right by default (digits by the spinner; columns of values line
// up).
func TestNumberInput_DefaultsToRightAlign(t *testing.T) {
	n := NewNumberInput("n")
	if n.input.Align != TextAlignRight {
		t.Errorf("NumberInput value should default to right-aligned, got %v", n.input.Align)
	}
}
