package inputs

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"
)

func TestTextInput_MouseDownPositionsCaret(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("abcdefgh")
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 28})
	// Click in the middle of the 5th glyph (rune index 4). TextInput
	// renders the proportional UI face, so the click X is derived from
	// the actual glyph offsets; rounding parks the caret on 4 or 5.
	st := ti.themedStyle()
	offs := render.UITextCaretOffsets(ti.Text())
	clickX := st.Padding.Left + (offs[4]+offs[5])/2
	ti.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: clickX, Y: 14}})
	if ti.caretPos < 4 || ti.caretPos > 5 {
		t.Errorf("expected caret at 4 or 5, got %d", ti.caretPos)
	}
}

func TestTextInput_MouseDownClampsBeyondText(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("abc")
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 28})
	ti.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 500, Y: 14}})
	if ti.caretPos != 3 {
		t.Errorf("clicking past the end should park caret at len(text)=3, got %d", ti.caretPos)
	}
}

func TestTextInput_DoubleClickSelectsWord(t *testing.T) {
	// Single word: double-click anywhere inside selects the whole word
	// (same observable result as the old "select all" behaviour for
	// punctuation-free text).
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.SetText("hello")
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 28})
	ti.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 14}})
	a, b := ti.SelectionRange()
	if a != 0 || b != 5 {
		t.Errorf("double-click in single word should select [0,5), got [%d,%d)", a, b)
	}
}

// TestTextInput_DoubleClickSelectsSegmentBeforeDot is the rename-dialog
// case: double-clicking the "untitled" portion of "untitled.glimmer.go"
// must select just "untitled" so typing replaces the stem and leaves the
// extension alone. Regression: OnDoubleClick used to SelectAll, which
// erased the entire filename on the next keystroke.
func TestTextInput_DoubleClickSelectsSegmentBeforeDot(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.SetText("untitled.glimmer.go")
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 28})
	// Force the caret to land inside "untitled" by short-circuiting
	// caretFromXY through the rune index — geometry depends on font
	// metrics we don't want to pin in this test.
	ti.SetCaretPosition(4)
	pos := ti.CaretPosition()
	if pos != 4 {
		t.Fatalf("setup: caretFromXY mock failed, got %d", pos)
	}
	// Drive double-click via the documented entry point.
	ti.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 0, Y: 0}})
	a, b := ti.SelectionRange()
	// Note: OnDoubleClick re-computes caret from Pos via caretFromXY,
	// which lands at 0 (start of "untitled") for X=0. The selection
	// should still cover the full word "untitled" because the algorithm
	// extends both directions until isWordSep.
	if a != 0 || b != 8 {
		t.Errorf("double-click on 'untitled' should select [0,8), got [%d,%d)", a, b)
	}
	// Typing replaces the selected segment.
	ti.OnTextInput('z')
	if ti.Text() != "z.glimmer.go" {
		t.Errorf("type-replaces-selection: got %q, want %q", ti.Text(), "z.glimmer.go")
	}
}

func TestTextInput_DeleteKeyRemovesNextRune(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("abc")
	ti.caretPos = 1
	ti.selAnchor = 1
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if ti.Text() != "ac" {
		t.Errorf("Delete at caret=1 should leave \"ac\", got %q", ti.Text())
	}
	if ti.caretPos != 1 {
		t.Errorf("Delete should keep caret at 1, got %d", ti.caretPos)
	}
}

func TestTextInput_BackspaceWithSelectionRemovesRange(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("abcdef")
	ti.selAnchor = 1
	ti.caretPos = 4
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if ti.Text() != "aef" {
		t.Errorf("Backspace with selection should delete [1,4), got %q", ti.Text())
	}
	if ti.caretPos != 1 {
		t.Errorf("after deletion caret should sit at the join point, got %d", ti.caretPos)
	}
}

func TestTextInput_TypingReplacesSelection(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.selAnchor = 0
	ti.caretPos = 5
	ti.SetText("hello")
	ti.OnTextInput('X')
	if ti.Text() != "X" {
		t.Errorf("typing over a selection should replace it, got %q", ti.Text())
	}
}

func TestTextInput_CtrlASelectsAll(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("hello")
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	a, b := ti.SelectionRange()
	if a != 0 || b != 5 {
		t.Errorf("Ctrl+A should select all, got [%d,%d)", a, b)
	}
}

func TestTextInput_HomeAndEndJump(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("hello")
	ti.caretPos = 2
	ti.selAnchor = 2
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if ti.caretPos != 0 {
		t.Errorf("Home should park caret at 0, got %d", ti.caretPos)
	}
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if ti.caretPos != 5 {
		t.Errorf("End should park caret at len, got %d", ti.caretPos)
	}
}

func TestTextInput_ShiftArrowExtendsSelection(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("abcdef")
	ti.caretPos = 2
	ti.selAnchor = 2
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight, Modifiers: core.ModShift})
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight, Modifiers: core.ModShift})
	a, b := ti.SelectionRange()
	if a != 2 || b != 4 {
		t.Errorf("Shift+Right twice should extend to [2,4), got [%d,%d)", a, b)
	}
}

func TestTextInput_CtrlBackspaceDeletesWord(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("hello world")
	ti.caretPos = 11
	ti.selAnchor = 11
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace, Modifiers: core.ModCtrl})
	if ti.Text() != "hello " {
		t.Errorf("Ctrl+Backspace should delete \"world\", got %q", ti.Text())
	}
}

func TestTextInput_CopyPasteRoundTrip(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("hello")
	ti.selAnchor = 0
	ti.caretPos = 5
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	ti.caretPos = 5
	ti.selAnchor = 5
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	if ti.Text() != "hellohello" {
		t.Errorf("copy then paste should append the selection, got %q", ti.Text())
	}
}

func TestTextInput_CutDeletesSelectionAndCopies(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.SetText("abcdef")
	ti.selAnchor = 1
	ti.caretPos = 4
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyX, Modifiers: core.ModCtrl})
	if ti.Text() != "aef" {
		t.Errorf("Ctrl+X should delete the selection, got %q", ti.Text())
	}
	got, _ := clipboard.GetClipboard()
	if got != "bcd" {
		t.Errorf("Ctrl+X should put the cut text on the clipboard, got %q", got)
	}
}

func TestNumberInput_SetValueClampsToRange(t *testing.T) {
	n := NewNumberInput("n")
	n.SetRange(0, 10)
	n.SetValue(50)
	if n.Value() != 10 {
		t.Errorf("expected clamp to max 10, got %v", n.Value())
	}
	n.SetValue(-5)
	if n.Value() != 0 {
		t.Errorf("expected clamp to min 0, got %v", n.Value())
	}
}

func TestNumberInput_OnChangeFiresOnceOnDelta(t *testing.T) {
	n := NewNumberInput("n")
	calls := 0
	n.SubscribeChanged(func(_ float64) { calls++ })
	n.SetValue(5)
	if calls != 1 {
		t.Errorf("expected 1 call after first set, got %d", calls)
	}
	n.SetValue(5)
	if calls != 1 {
		t.Errorf("setting same value should not fire OnChange, got %d", calls)
	}
	n.SetValue(6)
	if calls != 2 {
		t.Errorf("expected 2 calls after change, got %d", calls)
	}
}

func TestNumberInput_TextEditWritesValue(t *testing.T) {
	n := NewNumberInput("n")
	// Simulate the user typing: fire the changed publisher directly
	// (same path the dispatcher takes after each keystroke).
	n.input.SetText("42")
	n.input.changed.Publish("42")
	if n.Value() != 42 {
		t.Errorf("expected Value=42 after text edit, got %v", n.Value())
	}
}

func TestNumberInput_UpDownButtonsStep(t *testing.T) {
	n := NewNumberInput("n")
	// Switch to Spinner style — the flanking +/- buttons only exist in
	// that style (Adornment uses a single stacked end-adornment widget).
	n.SetSpinnerStyle(NumberInputSpinner)
	n.Step = 5
	n.upButton.TriggerClick()
	if n.Value() != 5 {
		t.Errorf("up should step by 5, got %v", n.Value())
	}
	n.downButton.TriggerClick()
	n.downButton.TriggerClick()
	if n.Value() != -5 {
		t.Errorf("down twice should leave -5, got %v", n.Value())
	}
}

func TestNumberInput_WheelAdjusts(t *testing.T) {
	n := NewNumberInput("n")
	n.SetSpinnerStyle(NumberInputAdornment) // default Plain ignores the wheel entirely
	n.Step = 2
	// Wheel is focus-gated: an unfocused field ignores the wheel so
	// scrolling the page past it can't nudge the value.
	n.OnWheel(&core.WheelEvent{DY: 1})
	if n.Value() != 0 {
		t.Errorf("unfocused wheel should be ignored, got %v", n.Value())
	}
	n.input.SetFocused(true)
	n.OnWheel(&core.WheelEvent{DY: 1})
	if n.Value() != 2 {
		t.Errorf("focused wheel up should step by Step, got %v", n.Value())
	}
	n.OnWheel(&core.WheelEvent{DY: -1})
	if n.Value() != 0 {
		t.Errorf("focused wheel down should reverse, got %v", n.Value())
	}
}

func TestNumberInput_PlainIgnoresWheelEvenFocused(t *testing.T) {
	n := NewNumberInput("n")
	n.Step = 2
	n.SetSpinnerStyle(NumberInputPlain)
	n.input.SetFocused(true)
	n.OnWheel(&core.WheelEvent{DY: 1})
	if n.Value() != 0 {
		t.Errorf("plain style should ignore the wheel entirely, got %v", n.Value())
	}
	// Arrow keys still step a focused plain field.
	n.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if n.Value() != 2 {
		t.Errorf("plain style arrow-up should step by Step, got %v", n.Value())
	}
}

func TestNumberInput_DecimalsControlsFormatting(t *testing.T) {
	n := NewNumberInput("n")
	n.Decimals = 2
	n.SetValue(3.14159)
	if n.input.Text() != "3.14" {
		t.Errorf("expected 2-decimal formatting, got %q", n.input.Text())
	}
}

func TestNumberInput_Smoke(t *testing.T) {
	n := NewNumberInput("n")
	smokeTest(t, "NumberInput", n)
}

const drawSize = 200

func smokeTest(t *testing.T, name string, w core.Widget) {
	t.Helper()
	natural := w.Measure(render.Constraints{MaxW: drawSize, MaxH: drawSize})
	if natural.W <= 0 || natural.H <= 0 {
		t.Fatalf("%s: expected non-zero natural size, got %+v", name, natural)
	}
	w.Layout(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	if w.Bounds().IsEmpty() {
		t.Fatalf("%s: bounds empty after Layout", name)
	}
	img := ebiten.NewImage(drawSize, drawSize)
	defer func() {
		// Ebiten guards At/ReadPixels outside RunGame with a panic. The
		// rounded-corner path in render.DrawBackgroundBorder caches its
		// output by sampling pixels, so widgets with rounded chrome will
		// trip that guard in unit tests. Recover and treat the panic as
		// a successful smoke (we still exercised Measure + Layout).
		if r := recover(); r != nil {
			s, _ := r.(string)
			if e, ok := r.(error); ok {
				s = e.Error()
			}
			if !strings.Contains(s, "command queue is not available") &&
				!strings.Contains(s, "ReadPixels") {
				panic(r)
			}
		}
	}()
	w.Draw(gpu.NewEbitenSurface(img))
}
