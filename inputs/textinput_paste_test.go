package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Paste must obey the same rules as typing: the per-rune acceptance rule
// (acceptsTextInputRune) instead of letting any clipboard text land in the
// field, and whitespace replaced rather than deleted so pasted words stay
// apart. SetText must clamp the scroll position so the painted window always
// intersects the new text.

// pasteText puts s on the in-memory stub clipboard and presses Ctrl+V in ti.
func pasteText(t *testing.T, ti *TextInput, s string) {
	t.Helper()
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	if err := clipboard.SetClipboard(s); err != nil {
		t.Fatalf("seed clipboard: %v", err)
	}
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
}

func newPasteField(typ theme.TextInputType, multiline bool) *TextInput {
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.Type = typ
	ti.Multiline = multiline
	return ti
}

func TestTextInputPasteObeysNumberFilter(t *testing.T) {
	// The 12a,3.5x case: only 0-9, '.' and '-' survive — exactly what the
	// field's typed-input filter accepts.
	num := newPasteField(theme.TextInputTypeNumber, false)
	num.SetText("")
	pasteText(t, num, "12a,3.5x")
	if got := num.Text(); got != "123.5" {
		t.Errorf("Number field paste: got %q, want %q", got, "123.5")
	}

	// NaN / 1e9: 'N', 'a', 'e' are rejected; '.' and the digits survive.
	na := newPasteField(theme.TextInputTypeNumber, false)
	pasteText(t, na, "NaN")
	if got := na.Text(); got != "" {
		t.Errorf("Number field paste of NaN: got %q, want %q (nothing accepted)", got, "")
	}
	ex := newPasteField(theme.TextInputTypeNumber, false)
	pasteText(t, ex, "1e9")
	if got := ex.Text(); got != "19" {
		t.Errorf("Number field paste of 1e9: got %q, want %q", got, "19")
	}

	// Whitespace is dropped in a Number field (it is not accepted).
	ws := newPasteField(theme.TextInputTypeNumber, false)
	pasteText(t, ws, "1,234.5")
	if got := ws.Text(); got != "1234.5" {
		t.Errorf("Number field paste of 1,234.5: got %q, want %q", got, "1234.5")
	}

	// A Text field is unaffected: any printable text lands verbatim.
	txt := newPasteField(theme.TextInputTypeText, false)
	pasteText(t, txt, "12a,3.5x")
	if got := txt.Text(); got != "12a,3.5x" {
		t.Errorf("Text field paste: got %q, want %q", got, "12a,3.5x")
	}
}

func TestTextInputPasteKeepsWordsApart(t *testing.T) {
	// Single-line: every run of tab/CR/LF becomes one space.
	one := newPasteField(theme.TextInputTypeText, false)
	pasteText(t, one, "a\tb\r\nc")
	if got := one.Text(); got != "a b c" {
		t.Errorf("single-line paste: got %q, want %q", got, "a b c")
	}

	// Leading and trailing whitespace runs add no space.
	edge := newPasteField(theme.TextInputTypeText, false)
	pasteText(t, edge, "  \na\tb\r\n  ")
	if got := edge.Text(); got != "a b" {
		t.Errorf("single-line paste with edge breaks: got %q, want %q", got, "a b")
	}

	// Multiline: \r\n becomes \n (breaks kept), a tab becomes one space.
	many := newPasteField(theme.TextInputTypeText, true)
	pasteText(t, many, "a\r\nb\tc")
	if got := many.Text(); got != "a\nb c" {
		t.Errorf("multiline paste: got %q, want %q", got, "a\nb c")
	}
}

func TestTextInputSetTextClampsScroll(t *testing.T) {
	// The headless setup the existing inputs draw tests use: a theme with the
	// tokens the field's paint path reads (installChatTheme is the same
	// hand-built theme), then layout and draw on a CPU surface.
	installChatTheme(t)

	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.Multiline = true
	ti.MaxRows = 3
	// 50 lines: scrolled to the end, the painted window is rows 47..49.
	var sb strings.Builder
	for i := 0; i < 50; i++ {
		if i > 0 {
			sb.WriteByte('\n')
		}
		sb.WriteString("line")
		sb.WriteString(string(rune('0' + i%10)))
	}
	ti.SetText(sb.String())
	ti.OnWheel(&core.WheelEvent{DY: -100})
	if ti.scrollLine == 0 {
		t.Fatalf("scroll should have moved off the first row, got scrollLine = %d", ti.scrollLine)
	}

	// A data-binding refresh / form reset replaces the value with two lines.
	ti.SetText("first\nsecond")
	if ti.scrollLine != 0 {
		t.Errorf("SetText did not clamp the scroll position: scrollLine = %d, want 0", ti.scrollLine)
	}

	// A headless draw must paint the first line, not blank rows.
	sz := ti.Measure(render.Constraints{})
	ti.Layout(render.Rect{W: sz.W, H: sz.H})
	surf := canvas.NewCPUSurface(sz.W, sz.H)
	ti.Draw(surf)
	img := surf.Image()

	rowInk := func(y int) int {
		n := 0
		for x := 0; x < img.Bounds().Dx(); x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				n++
			}
		}
		return n
	}
	// Locate the first painted text row (any glyph ink below the chrome),
	// then check the row after it carries ink too — a two-line text painted
	// from row 0 shows both lines; a stale scroll window would paint nothing.
	first := -1
	for y := 0; y < img.Bounds().Dy(); y++ {
		if rowInk(y) > 0 {
			first = y
			break
		}
	}
	if first < 0 {
		t.Fatalf("draw painted no text at all")
	}
	if rowInk(first) == 0 || rowInk(first+render.UITextHeight) == 0 {
		t.Errorf("painted rows are blank: ink at row %d = %d, row %d = %d; want both painted",
			first, rowInk(first), first+render.UITextHeight, rowInk(first+render.UITextHeight))
	}
}
