package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// applyDefaultTheme installs a minimal in-test theme so themedStyle() resolves
// against populated variant tables. We can't import the themes package here
// (that would close an import cycle through the glimmer top-level aliases),
// so we synthesise enough of the per-variant style table to exercise the
// widget under test.
func applyDefaultTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	primary := color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff}
	outline := color.RGBA{R: 0x93, G: 0x8f, B: 0x99, A: 0xff}
	onSurface := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	surface := color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff}
	mk := &theme.Theme{
		Tokens: theme.Tokens{
			Primary:             primary,
			OnSurface:           onSurface,
			OnSurfaceVariant:    onSurface,
			Outline:             outline,
			SurfaceDim:          surface,
			SurfaceHighest:      color.RGBA{R: 0x36, G: 0x34, B: 0x3b, A: 0xff},
			MotionDurationShort: 6,
			Error:               color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff},
		},
	}
	theme.SetTheme(mk)
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestTextInput_VariantSelectsRightStyleTable(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	ti.SetFocused(true)

	// Outlined: BorderWidth > 0 + BorderRadius > 0 (full rect).
	ti.SetVariant(theme.TextInputOutlined)
	st := ti.themedStyle()
	if st.BorderWidth == 0 || st.BorderRadius == 0 {
		t.Errorf("outlined variant should have border + radius, got BW=%d BR=%d",
			st.BorderWidth, st.BorderRadius)
	}

	// Filled: BorderWidth > 0 (the underline) but no rect border radius.
	ti.SetVariant(theme.TextInputFilled)
	st = ti.themedStyle()
	if st.BorderWidth == 0 {
		t.Errorf("filled variant focused should carry an underline width, got BW=%d", st.BorderWidth)
	}
	if st.BackgroundColor == nil {
		t.Errorf("filled variant should fill its background, got nil")
	}

	// Bare: transparent at idle but a focus/error rect border when active.
	ti.SetVariant(theme.TextInputBare)
	st = ti.themedStyle()
	if st.BorderWidth == 0 {
		t.Errorf("bare variant focused should carry a border width, got BW=%d", st.BorderWidth)
	}
}

func TestTextInput_SizeSmallShrinksPadding(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	med := ti.themedStyle().Padding
	ti.SetSize(theme.TextInputSizeSmall)
	small := ti.themedStyle().Padding
	if small.Top >= med.Top || small.Bottom >= med.Bottom {
		t.Errorf("small size should reduce vertical padding (med=%v small=%v)", med, small)
	}
}

func TestTextInput_LabelHelperErrorRowsExpandHeight(t *testing.T) {
	applyDefaultTheme(t)
	ti := NewTextInput("ti")
	bare := ti.Measure(render.Constraints{}).H
	ti.SetLabel("Username")
	ti.SetHelperText("letters and digits only")
	withRows := ti.Measure(render.Constraints{}).H
	if withRows <= bare {
		t.Errorf("label + helper text should grow height, bare=%d with=%d", bare, withRows)
	}
	// Switching to error state still reserves the same row (now showing
	// ErrorText instead of HelperText) — height shouldn't shrink.
	ti.SetHelperText("")
	ti.SetError(true)
	ti.SetErrorText("name is required")
	withErr := ti.Measure(render.Constraints{}).H
	if withErr < withRows {
		t.Errorf("error row should reserve the same height as the helper row, withRows=%d witherr=%d", withRows, withErr)
	}
}

func TestTextInput_MultilineEnterInsertsNewline(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("hello")
	ti.caretPos = 5
	ti.selAnchor = 5
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if ti.Text() != "hello\n" {
		t.Errorf("multiline Enter should insert \\n, got %q", ti.Text())
	}
	// Single-line mode falls back to submit, no newline insertion.
	ti2 := NewTextInput("ti2")
	ti2.SetText("hello")
	ti2.caretPos = 5
	ti2.selAnchor = 5
	ti2.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if ti2.Text() != "hello" {
		t.Errorf("single-line Enter must not insert \\n, got %q", ti2.Text())
	}
}

func TestTextInput_MultilineArrowsTraverseLines(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("abc\ndefg")
	// Place caret at column 2 of line 0 (index 2).
	ti.caretPos = 2
	ti.selAnchor = 2
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if ti.caretPos != 6 { // line 1 starts at index 4; col 2 → index 6
		t.Errorf("ArrowDown column-preserve failed, got caret=%d (want 6)", ti.caretPos)
	}
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if ti.caretPos != 2 {
		t.Errorf("ArrowUp column-preserve failed, got caret=%d (want 2)", ti.caretPos)
	}
}

func TestTextInput_MultilineHomeEndStayOnLine(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Multiline = true
	ti.SetText("abc\ndefg")
	ti.caretPos = 6 // column 2 of line 1
	ti.selAnchor = 6
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if ti.caretPos != 4 {
		t.Errorf("Home should jump to start of current line (4), got %d", ti.caretPos)
	}
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if ti.caretPos != 8 {
		t.Errorf("End should jump to end of current line (8), got %d", ti.caretPos)
	}
}

func TestTextInput_PasswordMasksDisplay(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Type = theme.TextInputTypePassword
	ti.SetText("secret")
	rendered := ti.displayText()
	if rendered != strings.Repeat("•", 6) {
		t.Errorf("password masking failed: got %q", rendered)
	}
	// The actual Text value is preserved for clipboard copy.
	if ti.Text() != "secret" {
		t.Errorf("Text field should not be mutated by password masking, got %q", ti.Text())
	}
}

func TestTextInput_NumberFiltersInput(t *testing.T) {
	ti := NewTextInput("ti")
	ti.Type = theme.TextInputTypeNumber
	for _, r := range "12.3-x4" {
		ti.OnTextInput(r)
	}
	// Letters rejected; digits, '.', '-' kept.
	if ti.Text() != "12.3-4" {
		t.Errorf("number filter rejected wrong runes, got %q (want %q)", ti.Text(), "12.3-4")
	}
}

func TestTextInput_MaxLengthRejectsOverflow(t *testing.T) {
	ti := NewTextInput("ti")
	ti.MaxLength = 3
	for _, r := range "abcdef" {
		ti.OnTextInput(r)
	}
	if ti.Text() != "abc" {
		t.Errorf("MaxLength=3 should cap input, got %q", ti.Text())
	}
}

func TestTextInput_AdornmentsAppearInChildren(t *testing.T) {
	ti := NewTextInput("ti")
	start := NewTextInput("start") // any widget — using TextInput here for type convenience
	end := NewTextInput("end")
	ti.StartAdornment = start
	ti.EndAdornment = end
	kids := ti.Children()
	hasStart, hasEnd := false, false
	for _, c := range kids {
		if c == core.Widget(start) {
			hasStart = true
		}
		if c == core.Widget(end) {
			hasEnd = true
		}
	}
	if !hasStart || !hasEnd {
		t.Errorf("adornments missing from Children: start=%v end=%v", hasStart, hasEnd)
	}
}

func TestTextInput_LineStartEnd(t *testing.T) {
	ti := NewTextInput("ti")
	ti.SetText("abc\ndefg\nhi")
	cases := []struct {
		pos       int
		wantStart int
		wantEnd   int
	}{
		{0, 0, 3},   // line 0
		{2, 0, 3},   // line 0
		{3, 0, 3},   // at the '\n', still line 0
		{5, 4, 8},   // line 1 (col 1)
		{8, 4, 8},   // line 1 end
		{10, 9, 11}, // line 2
	}
	for _, c := range cases {
		if got := ti.lineStart(c.pos); got != c.wantStart {
			t.Errorf("lineStart(%d) = %d; want %d", c.pos, got, c.wantStart)
		}
		if got := ti.lineEnd(c.pos); got != c.wantEnd {
			t.Errorf("lineEnd(%d) = %d; want %d", c.pos, got, c.wantEnd)
		}
	}
}

// TestTextInput_BodyBoxHeightStaysNaturalWhenStretched guards the fix that
// prevents form-variant inputs from inflating their field box when a
// horizontal-layout sibling (e.g. a field with helper text) forces the
// row taller than the natural height.
func TestTextInput_BodyBoxHeightStaysNaturalWhenStretched(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("ti")
	ti.SetVariant(theme.TextInputOutlined)
	st := ti.themedStyle()
	naturalH := ti.fieldHeight(st) + ti.labelRow() + ti.helperRow()

	// Lay out the input taller than its natural size (simulates a horizontal
	// layout row where a sibling has a helper-text row).
	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: naturalH + 30})

	if got, want := ti.bodyBoxHeight(st), ti.fieldHeight(st); got != want {
		t.Errorf("bodyBoxHeight = %d, want %d (= fieldHeight); Outlined inputs must not inflate when stretched", got, want)
	}
}

// TestTextInput_VerticalOffsetCenters confirms that a form input stretched
// beyond its natural height returns a non-zero verticalOffset equal to half
// the extra space, so the chrome group is centred.
func TestTextInput_VerticalOffsetCenters(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("ti")
	ti.SetVariant(theme.TextInputOutlined)
	st := ti.themedStyle()
	naturalH := ti.fieldHeight(st) + ti.labelRow() + ti.helperRow()
	extra := 20

	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: naturalH + extra})

	if got, want := ti.verticalOffset(st), extra/2; got != want {
		t.Errorf("verticalOffset = %d, want %d", got, want)
	}
}

// TestTextInput_BareVariantStillFills confirms that Bare cells retain the
// expand-to-fill behaviour (for cell editors in Tree rows).
func TestTextInput_BareVariantStillFills(t *testing.T) {
	applyDefaultTheme(t)

	ti := NewTextInput("ti")
	ti.SetVariant(theme.TextInputBare)
	st := ti.themedStyle()
	naturalH := ti.fieldHeight(st) + ti.labelRow() + ti.helperRow()
	stretchedH := naturalH + 20

	ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: stretchedH})

	if got, want := ti.bodyBoxHeight(st), stretchedH; got != want {
		t.Errorf("Bare bodyBoxHeight = %d, want %d (Bare cells must fill their allocated height)", got, want)
	}
	if got := ti.verticalOffset(st); got != 0 {
		t.Errorf("Bare verticalOffset = %d, want 0", got)
	}
}
