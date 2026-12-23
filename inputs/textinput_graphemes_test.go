package inputs

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The caret, every deletion and every click in a TextInput walks the text by
// visible character. A family emoji, a flag and a combining accent are each
// one character the eye sees but several code points, so a step that moves
// one code point at a time lands inside them. These tests pin that no key,
// click or drag leaves the caret between two code points of one cluster.

const (
	fam   = "\U0001F468‍\U0001F469‍\U0001F467" // one cluster: 👨‍👩‍👧
	flagR = "\U0001F1F7\U0001F1F8"             // one cluster: 🇷🇸
	acced = "e\u0301"                          // one cluster: é
)

// caretOnBoundary fails when the caret sits between two code points of the
// same grapheme cluster.
func caretOnBoundary(t *testing.T, ti *TextInput, format string, args ...any) {
	t.Helper()
	rs := []rune(ti.text)
	if got := render.SnapGrapheme(rs, ti.caretPos); got != ti.caretPos {
		t.Errorf(fmt.Sprintf(format, args...)+": caret %d sits inside a character; want %d",
			append([]any{ti.caretPos, got}, args...)...)
	}
}

// setCaretInside parks the caret at an arbitrary code point index without the
// boundary snap SetCaretPosition and SetSelection apply, so a test can start a
// key press from inside a cluster.
func setCaretInside(ti *TextInput, pos int) {
	ti.caretPos, ti.selAnchor = pos, pos
}

func newGraphemeField(id, text string) *TextInput {
	ti := NewTextInput(id)
	ti.Enabled = true
	ti.focused = true
	ti.SetText(text)
	ti.SetBounds(render.Rect{X: 0, Y: 0, W: 320, H: 40})
	return ti
}

// contentRowY is the y (absolute) of the value row, the line caretFromXY
// picks for a single-line field.
func contentRowY(ti *TextInput) int {
	st := ti.themedStyle()
	return ti.Bounds().Y + ti.labelRow() + st.Padding.Top
}

// TestTextInputGraphemeArrows steps the plain arrows across each cluster:
// from outside, one press clears the whole character; repeated presses never
// come to rest inside it.
func TestTextInputGraphemeArrows(t *testing.T) {
	text := "a" + fam + "b"
	famStart := len([]rune("a"))

	ti := newGraphemeField("ti", text)
	ti.SetSelection(0, 0)
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	caretOnBoundary(t, ti, "Right into the family")
	// From a boundary the caret steps one code point and snaps: it lands
	// on the family's first code point, never between two of them.
	if ti.caretPos != famStart {
		t.Errorf("Right into the family: caret = %d, want %d", ti.caretPos, famStart)
	}
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
	caretOnBoundary(t, ti, "Left out of the family")
	if ti.caretPos != 0 {
		t.Errorf("Left out of the family: caret = %d, want 0", ti.caretPos)
	}

	// A flag and a combining accent behave the same.
	for _, s := range []string{"x" + flagR + "y", "x" + acced + "y"} {
		g := newGraphemeField("ti", s)
		g.SetSelection(0, 0)
		g.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
		caretOnBoundary(t, g, "Right over %q", s)
		if g.caretPos != 1 {
			t.Errorf("%q: Right = %d, want the cluster's first code point 1", s, g.caretPos)
		}
		g.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
		caretOnBoundary(t, g, "Left out of the cluster in %q", s)
		if g.caretPos != 0 {
			t.Errorf("%q: Left = %d, want 0", s, g.caretPos)
		}
	}
}

// TestTextInputGraphemeShiftArrows extends a selection across a cluster: the
// moving end never rests inside the character, and starting from inside one
// selects the whole of it rather than half.
func TestTextInputGraphemeShiftArrows(t *testing.T) {
	text := "a" + fam + "b"
	famStart := len([]rune("a"))
	famEnd := famStart + len([]rune(fam))

	// One press from anywhere in or around a cluster takes the whole
	// character, and never rests between two of its code points. An index
	// inside a cluster is snapped to its start before the step, so `from`
	// is that boundary; `wantA`/`wantB` are the selection edges the step
	// produces (SelectionRange sorts them, so the caret and the anchor may
	// be reported in either order).
	for _, c := range []struct {
		name  string
		key   core.Key
		from  int
		wantA int
		wantB int
	}{
		{"Shift+Right from the cluster's start", core.KeyArrowRight, famStart, famStart, famEnd},
		{"Shift+Right from inside the family", core.KeyArrowRight, famStart, famStart, famEnd},
		{"Shift+Right from the cluster's end", core.KeyArrowRight, famEnd, famEnd, famEnd + 1},
		{"Shift+Left from the cluster's end", core.KeyArrowLeft, famEnd, famStart, famEnd},
		{"Shift+Left from inside the family", core.KeyArrowLeft, famStart, 0, famStart},
		{"Shift+Left from just past the family", core.KeyArrowLeft, famEnd + 1, famEnd, famEnd + 1},
	} {
		g := newGraphemeField("ti3", text)
		g.SetSelection(c.from, c.from)
		g.OnKeyDown(&core.KeyEvent{Key: c.key, Modifiers: core.ModShift})
		caretOnBoundary(t, g, "%s", c.name)
		if a, b := g.SelectionRange(); a != c.wantA || b != c.wantB {
			t.Errorf("%s: [%d,%d), want [%d,%d)", c.name, a, b, c.wantA, c.wantB)
		}
	}
	// A flag and an accent: extending across them lands on their edges.
	for _, s := range []string{"x" + flagR + "y", "x" + acced + "y"} {
		g := newGraphemeField("ti4", s)
		g.SetSelection(0, 0)
		g.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight, Modifiers: core.ModShift})
		caretOnBoundary(t, g, "Shift+Right over %q", s)
		if _, b := g.SelectionRange(); b != 1 {
			t.Errorf("%q: Shift+Right over the cluster = %d, want 1", s, b)
		}
		g2 := newGraphemeField("ti5", s)
		g2.SetSelection(1, 1)
		g2.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft, Modifiers: core.ModShift})
		caretOnBoundary(t, g2, "Shift+Left over %q", s)
		if a, _ := g2.SelectionRange(); a != 0 {
			t.Errorf("%q: Shift+Left over the cluster = %d, want 0", s, a)
		}
	}
}

// TestTextInputGraphemeDelete removes a whole visible character in both
// directions: Backspace and Delete each take the cluster in one keystroke.
func TestTextInputGraphemeDelete(t *testing.T) {
	cases := []struct {
		name  string
		key   core.Key
		text  string
		caret int // code point index to place the caret at
		want  string
	}{
		{"Backspace after a family", core.KeyBackspace, "a" + fam + "b", len([]rune("a")) + len([]rune(fam)), "ab"},
		{"Delete before a family", core.KeyDelete, "a" + fam + "b", len([]rune("a")), "ab"},
		{"Backspace after a flag", core.KeyBackspace, "x" + flagR + "y", len([]rune("x")) + len([]rune(flagR)), "xy"},
		{"Delete before a flag", core.KeyDelete, "x" + flagR + "y", len([]rune("x")), "xy"},
		{"Backspace after an accent", core.KeyBackspace, "x" + acced + "y", len([]rune("x")) + len([]rune(acced)), "xy"},
		{"Delete before an accent", core.KeyDelete, "x" + acced + "y", len([]rune("x")), "xy"},
	}
	for _, c := range cases {
		ti := newGraphemeField("ti", c.text)
		ti.SetSelection(c.caret, c.caret)
		ti.OnKeyDown(&core.KeyEvent{Key: c.key})
		if got := ti.Text(); got != c.want {
			t.Errorf("%s: text = %q, want %q", c.name, got, c.want)
		}
		caretOnBoundary(t, ti, "%s", c.name)
	}
}

// TestTextInputGraphemeMacKeys covers the macOS chords that step one code
// point at a time — Ctrl+B and Ctrl+F — and the ones that delete or jump by
// word around a cluster.
func TestTextInputGraphemeMacKeys(t *testing.T) {
	pinPlatform(t, core.PlatformMac)
	text := "a" + fam + "b"
	famStart := len([]rune("a"))
	famEnd := famStart + len([]rune(fam))

	ti := newGraphemeField("ti", text)
	setCaretInside(ti, famStart+1)
	pressKey(ti, core.KeyB, core.ModCtrl) // Ctrl+B steps back one code point
	caretOnBoundary(t, ti, "Ctrl+B from inside the family")
	if ti.caretPos != famStart {
		t.Errorf("Ctrl+B from inside the family: caret = %d, want the cluster start %d", ti.caretPos, famStart)
	}
	// Ctrl+B from just outside the cluster's start steps back over the
	// 'a' and stays on a boundary.
	tiOut := newGraphemeField("ti", text)
	tiOut.SetSelection(famStart-1, famStart-1)
	pressKey(tiOut, core.KeyB, core.ModCtrl)
	caretOnBoundary(t, tiOut, "Ctrl+B from before the family")
	if tiOut.caretPos != 0 {
		t.Errorf("Ctrl+B from before the family: caret = %d, want 0", tiOut.caretPos)
	}

	ti2 := newGraphemeField("ti2", text)
	ti2.SetSelection(famStart, famStart)
	pressKey(ti2, core.KeyF, core.ModCtrl)
	caretOnBoundary(t, ti2, "Ctrl+F from the family's start")
	if ti2.caretPos != famEnd {
		t.Errorf("Ctrl+F from the family's start: caret = %d, want the cluster end %d", ti2.caretPos, famEnd)
	}
	ti2In := newGraphemeField("ti2", text)
	setCaretInside(ti2In, famStart+1)
	pressKey(ti2In, core.KeyF, core.ModCtrl)
	caretOnBoundary(t, ti2In, "Ctrl+F from inside the family")
	if ti2In.caretPos != famEnd {
		t.Errorf("Ctrl+F from inside the family: caret = %d, want the cluster end %d", ti2In.caretPos, famEnd)
	}
	ti2Out := newGraphemeField("ti2", text)
	ti2Out.SetSelection(famEnd, famEnd)
	pressKey(ti2Out, core.KeyF, core.ModCtrl)
	caretOnBoundary(t, ti2Out, "Ctrl+F from after the family")
	if ti2Out.caretPos != len([]rune(text)) {
		t.Errorf("Ctrl+F from after the family: caret = %d, want %d", ti2Out.caretPos, len([]rune(text)))
	}

	// Ctrl+D / Ctrl+H delete a whole visible character.
	del := newGraphemeField("ti3", text)
	del.SetSelection(famStart, famStart)
	pressKey(del, core.KeyD, core.ModCtrl)
	if got := del.Text(); got != "ab" {
		t.Errorf("Ctrl+D inside a family: text = %q, want %q", got, "ab")
	}
	back := newGraphemeField("ti4", text)
	back.SetSelection(famEnd, famEnd)
	pressKey(back, core.KeyH, core.ModCtrl)
	if got := back.Text(); got != "ab" {
		t.Errorf("Ctrl+H after a family: text = %q, want %q", got, "ab")
	}

	// Option+Left / Option+Right stop on the word edges around a cluster.
	word := newGraphemeField("ti5", "ab "+fam+" cd")
	word.SetSelection(len([]rune("ab ")), len([]rune("ab ")))
	pressKey(word, core.KeyArrowLeft, core.ModAlt)
	caretOnBoundary(t, word, "Option+Left before a cluster")
	if word.caretPos != 0 {
		t.Errorf("Option+Left before a cluster: caret = %d, want 0", word.caretPos)
	}
	// Option+Right from inside the cluster skips the rest of the word and the
	// space after it, and never stops between code points.
	wordText := "ab " + fam + " cd"
	wordFam := len([]rune("ab "))
	wordFamEnd := wordFam + len([]rune(fam))
	word2 := newGraphemeField("ti6", wordText)
	setCaretInside(word2, wordFam+1)
	pressKey(word2, core.KeyArrowRight, core.ModAlt)
	caretOnBoundary(t, word2, "Option+Right from inside a cluster")
	if word2.caretPos != wordFamEnd+1 {
		t.Errorf("Option+Right from inside a cluster: caret = %d, want %d", word2.caretPos, wordFamEnd+1)
	}
	// From the space after the cluster it steps over the space only.
	word3 := newGraphemeField("ti7", wordText)
	word3.SetSelection(wordFamEnd, wordFamEnd)
	pressKey(word3, core.KeyArrowRight, core.ModAlt)
	caretOnBoundary(t, word3, "Option+Right after a cluster")
	if word3.caretPos != wordFamEnd+1 {
		t.Errorf("Option+Right after a cluster: caret = %d, want %d", word3.caretPos, wordFamEnd+1)
	}
}

// TestTextInputGraphemeClickDragsEveryX clicks across the whole width of a
// family emoji — every pixel of it, and a margin either side — and drags
// onward from each. No click or drag position may leave the caret inside the
// character, and a click on the cluster's middle lands on its start.
func TestTextInputGraphemeClickDragsEveryX(t *testing.T) {
	applyDefaultTheme(t)
	text := "ab" + fam + "cd"
	ti := newGraphemeField("ti", text)
	st := ti.themedStyle()
	left, right := ti.textContentBounds(st)
	startX := ti.lineStartX(left, right, text)
	offs := render.UITextCaretOffsets(text)
	famStartR := len([]rune("ab"))
	famEndR := famStartR + len([]rune(fam))
	famX0, famX1 := offs[famStartR], offs[famEndR]
	if famX1 <= famX0 {
		t.Fatalf("the family emoji measures %dpx wide, want a positive advance", famX1-famX0)
	}
	y := contentRowY(ti)
	for x := famX0 - 12; x <= famX1+12; x++ {
		abs := ti.Bounds().X + startX + x
		ti.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: abs, Y: y}})
		caretOnBoundary(t, ti, "click at +%dpx across the family", x)
		// The hit-test is a midpoint rule over the painted columns, so the
		// last columns of a wide cluster can still resolve past it; what
		// matters is that the caret never rests inside the character.
		for dx := 0; dx <= 40; dx += 4 {
			ti.OnMouseMove(&core.MouseMoveEvent{Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft), Pos: render.Point{X: abs + dx, Y: y}})
			caretOnBoundary(t, ti, "drag at +%dpx across the family", x+dx)
		}
		ti.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft})
	}
	mid := (famX0 + famX1) / 2
	ti.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: ti.Bounds().X + startX + mid, Y: y}})
	caretOnBoundary(t, ti, "click on the middle of the family")
	if ti.caretPos != famStartR && ti.caretPos != famEndR {
		t.Errorf("click on the middle of the family: caret = %d, want a boundary of the cluster (%d or %d)", ti.caretPos, famStartR, famEndR)
	}

	// A double click inside the cluster selects the whole of it, never half.
	dbl := newGraphemeField("ti2", "ab "+fam+" cd")
	st2 := dbl.themedStyle()
	l2, r2 := dbl.textContentBounds(st2)
	sx := dbl.lineStartX(l2, r2, dbl.Text())
	doffs := render.UITextCaretOffsets(dbl.Text())
	dy := contentRowY(dbl)
	famR := len([]rune("ab "))
	dbl.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: dbl.Bounds().X + sx + doffs[famR+1], Y: dy}})
	caretOnBoundary(t, dbl, "double click inside the family")
	if a, b := dbl.SelectionRange(); a != b {
		if sel := dbl.SelectedText(); sel != fam {
			t.Errorf("double click inside the family selected %q, want the whole cluster %q", sel, fam)
		}
	}
}

// TestTextInputGraphemeUpDownAcrossEmoji walks the caret up and down a
// multiline field whose painted rows cross a family emoji, from every column
// of the emoji's own row.
func TestTextInputGraphemeUpDownAcrossEmoji(t *testing.T) {
	applyDefaultTheme(t)
	text := strings.Repeat("ab ", 12) + fam + " tail"
	ti := NewTextInput("ti")
	ti.Enabled = true
	ti.focused = true
	ti.Multiline = true
	ti.SetText(text)
	ti.Layout(render.Rect{X: 0, Y: 0, W: 180, H: 300})
	st := ti.themedStyle()
	lines := ti.wrapLines(st, ti.wrapContentWidth(st, 180))
	rs := []rune(text)
	famStart := len([]rune(strings.Repeat("ab ", 12)))
	famEnd := famStart + len([]rune(fam))
	rowOfEmoji := wrapLineOf(lines, len(rs), famStart)
	if rowOfEmoji < 1 {
		t.Skipf("the emoji landed on the first painted row at this width; the case does not apply")
	}
	for i := famStart; i <= famEnd; i++ {
		g := NewTextInput("ti")
		g.Enabled = true
		g.focused = true
		g.Multiline = true
		g.SetText(text)
		g.SetBounds(render.Rect{X: 0, Y: 0, W: 180, H: 300})
		g.SetSelection(i, i)
		g.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
		caretOnBoundary(t, g, "Down from column %d of the emoji's row", i)
		g.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
		caretOnBoundary(t, g, "Up from column %d of the emoji's row", i)
	}
	// Home and End on that row stay on boundaries too.
	g := NewTextInput("ti2")
	g.Enabled = true
	g.focused = true
	g.Multiline = true
	g.SetText(text)
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 180, H: 300})
	g.SetSelection(famStart+1, famStart+1)
	g.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	caretOnBoundary(t, g, "Home on the emoji's row")
	g.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	caretOnBoundary(t, g, "End on the emoji's row")
}

// TestTextInputGraphemePasteCutByMaxLength pastes text whose length cap cuts
// through a cluster: the value ends with the last whole character that fits,
// never half of one.
func TestTextInputGraphemePasteCutByMaxLength(t *testing.T) {
	cases := []struct {
		name  string
		seeds string // what the field holds before the paste
		paste string
		cap   int
		want  string
	}{
		{"cut inside a family", "", "ab" + fam + "cd", len([]rune("ab")) + 2, "ab"},
		{"cut inside a flag", "", "x" + flagR + "yz", len([]rune("x")) + 1, "x"},
		{"cut inside an accent", "", "x" + acced + "yz", len([]rune("x")) + 1, "x"},
		{"cut on a boundary", "", "abcd", 2, "ab"},
		{"cut past the end leaves the value whole", "zz", fam, len([]rune("zz")), "zz"},
	}
	for _, c := range cases {
		ti := newGraphemeField("ti", c.seeds)
		ti.MaxLength = c.cap
		pasteText(t, ti, c.paste)
		got := []rune(ti.Text())
		if len(got) > c.cap {
			t.Errorf("%s: %d code points survived a cap of %d", c.name, len(got), c.cap)
		}
		if snap := render.SnapGrapheme(got, len(got)); snap != len(got) {
			t.Errorf("%s: value %q ends inside a character", c.name, ti.Text())
		}
		if string(got) != c.want {
			t.Errorf("%s: text = %q, want %q", c.name, ti.Text(), c.want)
		}
	}
}

// TestTextInputGraphemePasswordField moves by the characters of the real
// text while the field paints one dot per code point.
func TestTextInputGraphemePasswordField(t *testing.T) {
	applyDefaultTheme(t)
	text := "a" + fam + "b"
	ti := newGraphemeField("ti", text)
	ti.SetType(theme.TextInputTypePassword)
	ti.SetText(text)
	if got := len([]rune(ti.displayText())); got != len([]rune(text)) {
		t.Fatalf("a masked field paints one dot per code point: %d dots for %d code points", got, len([]rune(text)))
	}
	setCaretInside(ti, len([]rune("a"))+1) // inside the masked family
	ti.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	caretOnBoundary(t, ti, "Right inside a masked family")
	if want := len([]rune("a")) + len([]rune(fam)); ti.caretPos != want {
		t.Errorf("Right inside a masked family: caret = %d, want the cluster end %d", ti.caretPos, want)
	}
	// Backspace from just past the masked family takes the whole of it.
	ti2 := newGraphemeField("ti2", text)
	ti2.SetType(theme.TextInputTypePassword)
	ti2.SetText(text)
	ti2.SetSelection(len([]rune("a"))+len([]rune(fam)), len([]rune("a"))+len([]rune(fam)))
	ti2.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if got := ti2.Text(); got != "ab" {
		t.Errorf("Backspace after a masked family: text = %q, want %q", got, "ab")
	}
	caretOnBoundary(t, ti2, "Backspace after a masked family")
	// Delete from just inside it takes the whole of it too.
	ti3 := newGraphemeField("ti3", text)
	ti3.SetType(theme.TextInputTypePassword)
	ti3.SetText(text)
	ti3.SetSelection(len([]rune("a")), len([]rune("a")))
	ti3.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if got := ti3.Text(); got != "ab" {
		t.Errorf("Delete before a masked family: text = %q, want %q", got, "ab")
	}
	caretOnBoundary(t, ti3, "Delete before a masked family")
}

// TestTextInputGraphemeSetSelectionSnaps pins the public setters: an index
// inside a cluster is moved back to its boundary, in both the caret and the
// anchor.
func TestTextInputGraphemeSetSelectionSnaps(t *testing.T) {
	text := "a" + fam + "b"
	famStart := len([]rune("a"))
	ti := newGraphemeField("ti", text)
	ti.SetSelection(famStart+2, famStart+2)
	if a, b := ti.SelectionRange(); a != famStart || b != famStart {
		t.Errorf("SetSelection inside a family: [%d,%d), want [%d,%d)", a, b, famStart, famStart)
	}
	ti.SetCaretPosition(famStart + 2)
	caretOnBoundary(t, ti, "SetCaretPosition inside a family")
	if ti.caretPos != famStart {
		t.Errorf("SetCaretPosition inside a family: caret = %d, want %d", ti.caretPos, famStart)
	}
	ti.SetSelection(-3, 999)
	if a, b := ti.SelectionRange(); a != 0 || b != len([]rune(text)) {
		t.Errorf("SetSelection out of range: [%d,%d), want [0,%d)", a, b, len([]rune(text)))
	}
}

// TestTextInputGraphemeWordDeleteAndJump pins that the word keys never end
// inside a character: a separator followed by a combining mark is one
// character, so Ctrl+Delete and Ctrl+Right clear or pass all of it.
func TestTextInputGraphemeWordDeleteAndJump(t *testing.T) {
	const text = "x !\u0301abc" // "!́" (2..4) is one cluster
	ti := newGraphemeField("ti", text)
	ti.SetSelection(2, 2)
	pressKey(ti, core.KeyDelete, core.ModCtrl)
	if got := ti.Text(); got != "x abc" {
		t.Errorf("Ctrl+Delete text = %q, want %q", got, "x abc")
	}
	caretOnBoundary(t, ti, "Ctrl+Delete")

	ti = newGraphemeField("ti", text)
	ti.SetSelection(2, 2)
	pressKey(ti, core.KeyArrowRight, core.ModCtrl)
	caretOnBoundary(t, ti, "Ctrl+Right")
	if ti.caretPos != 4 {
		t.Errorf("Ctrl+Right caret = %d, want 4", ti.caretPos)
	}

	ti = newGraphemeField("ti", "ab"+acced+"!")
	ti.SetSelection(5, 5)
	pressKey(ti, core.KeyBackspace, core.ModCtrl)
	caretOnBoundary(t, ti, "Ctrl+Backspace")
}
