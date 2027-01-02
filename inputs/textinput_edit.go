package inputs

import (
	"strings"
	"unicode"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// filterPastedText applies the typing acceptance rule (acceptsTextInputRune)
// to clipboard text rune by rune, so paste obeys the same per-rune rules as
// typing: rejected runes are dropped and the rest is kept. Whitespace the
// rule drops is replaced rather than simply deleted, so pasting keeps words
// apart instead of fusing them:
//   - a Number field drops whitespace (it is not an accepted character);
//   - a single-line field turns every run of '\t', '\r', '\n' (in any mix)
//     into one space, adding no space at the very start or end;
//   - a multiline field turns '\r\n' and lone '\r' into '\n' (line breaks
//     are kept) and a tab into one space (the field cannot hold tabs).
func (t *TextInput) filterPastedText(s string) string {
	if t.Type == theme.TextInputTypeNumber {
		var b strings.Builder
		for _, r := range s {
			if acceptsTextInputRune(t, r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	if t.Multiline {
		// Line breaks are kept as '\n'; a tab becomes one space.
		s = strings.ReplaceAll(s, "\r\n", "\n")
		s = strings.ReplaceAll(s, "\r", "\n")
		return strings.ReplaceAll(s, "\t", " ")
	}
	// Single-line: collapse each whitespace run to one space; no space at the
	// very start or end of the pasted text.
	out := collapseRunsToSpaces(s)
	trimmed := strings.Trim(out, " ")
	var b strings.Builder
	b.Grow(len(trimmed))
	for _, r := range trimmed {
		if acceptsTextInputRune(t, r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// collapseRunsToSpaces replaces every run of '\t', '\r', '\n' (in any mix)
// with a single space.
func collapseRunsToSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	pending := false
	for _, r := range s {
		if r == '\t' || r == '\r' || r == '\n' {
			pending = true
			continue
		}
		if pending && b.Len() > 0 {
			b.WriteRune(' ')
		}
		pending = false
		b.WriteRune(r)
	}
	return b.String()
}

// clampScrollLine clips scrollLine into the valid range given the current
// text and MaxRows configuration. Counts painted (wrapped) rows, so a long
// soft-wrapped line scrolls like the hard lines it paints as.
func (t *TextInput) clampScrollLine() {
	if !t.Multiline || t.MaxRows <= 0 {
		t.scrollLine = 0
		return
	}
	total := t.wrappedTotalNow()
	maxScroll := total - t.MaxRows
	if maxScroll < 0 {
		maxScroll = 0
	}
	if t.scrollLine < 0 {
		t.scrollLine = 0
	}
	if t.scrollLine > maxScroll {
		t.scrollLine = maxScroll
	}
}

// wrappedTotalNow is the unclamped painted-row count at the current bounds
// width, falling back to the logical count before first layout.
func (t *TextInput) wrappedTotalNow() int {
	st := t.themedStyle()
	if w := t.wrapWidthNow(st); w > 0 {
		return len(t.wrapLines(st, w))
	}
	return strings.Count(t.text, "\n") + 1
}

// revealCaretLine adjusts scrollLine so the caret's painted row is visible.
// Called after caret-moving operations (typing, arrow keys, enter) so the
// caret never drops off-screen in a tall multiline field.
func (t *TextInput) revealCaretLine() {
	if !t.Multiline || t.MaxRows <= 0 {
		return
	}
	caretLine := t.wrappedCaretLineNow()
	if caretLine < t.scrollLine {
		t.scrollLine = caretLine
	} else if caretLine >= t.scrollLine+t.MaxRows {
		t.scrollLine = caretLine - t.MaxRows + 1
	}
	t.clampScrollLine()
}

// wrappedCaretLineNow is the caret's painted row at the current bounds
// width, falling back to the logical row before first layout.
func (t *TextInput) wrappedCaretLineNow() int {
	st := t.themedStyle()
	if w := t.wrapWidthNow(st); w > 0 {
		lines := t.wrapLines(st, w)
		return wrapLineOf(lines, len([]rune(t.displayText())), t.caretPos)
	}
	caretLine, _ := runeIndexToLineCol(t.text, t.caretPos)
	return caretLine
}
func (t *TextInput) Update() {
	t.frameTick++
	if t.focused && !t.ReadOnlyEffective() && !t.typingOff {
		t.caretBlink++
		if t.caretBlink%40 == 0 { // blink every ~0.67s at 60fps
			t.RepaintSelf()
		}
	}
	// Notched-outline animation: target is 1 when the label should float
	// (focus / value / placeholder / forced), else 0. Advance floatTick toward
	// target across MotionDurationShort frames, repainting on each step.
	target := 0
	if t.labelShouldFloat() {
		target = 1
	}
	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	if target == 1 && t.floatTick < dur {
		t.floatTick++
		t.RepaintSelf()
	} else if target == 0 && t.floatTick > 0 {
		t.floatTick--
		t.RepaintSelf()
	}
	t.floatTarget = target
}

// SelectAll moves the anchor to 0 and the caret to the end so the entire
// value is highlighted. Triggered by double-click and Ctrl+A.
func (t *TextInput) SelectAll() {
	t.selAnchor = 0
	t.caretPos = len([]rune(t.text))
	t.caretBlink = 0
	t.Repaint()
}

// SetSelection sets the selection to runes [start, end). The caret lands at
// end and the anchor at start, so the next keystroke replaces the range
// (matching standard text-input behaviour for typing-over-selection). Out-
// of-range values are clamped. Pass start == end to place a bare caret.
//
// Either index may fall inside a visible character (a caller that counted
// bytes, or split a cluster in half); it is moved back to the boundary the
// eye sees, so a selection edge never cuts a character in two.
func (t *TextInput) SetSelection(start, end int) {
	rs := t.caretRunes()
	start = clampCaretIndex(rs, start)
	end = clampCaretIndex(rs, end)
	t.selAnchor = start
	t.caretPos = end
	t.caretBlink = 0
	t.Repaint()
}

// clampCaretIndex clips i into [0, len(rs)] and pulls it back to the start of
// the visible character it landed in.
func clampCaretIndex(rs []rune, i int) int {
	if i < 0 {
		return 0
	}
	if i > len(rs) {
		return len(rs)
	}
	return render.SnapGrapheme(rs, i)
}

// SelectionRange returns the [start, end) rune indices of the current
// selection. start == end when nothing is selected.
func (t *TextInput) SelectionRange() (int, int) {
	a, b := t.selAnchor, t.caretPos
	if a > b {
		a, b = b, a
	}
	return a, b
}

// SelectedText returns the substring under the current selection, or "" when
// nothing is selected.
func (t *TextInput) SelectedText() string {
	a, b := t.SelectionRange()
	if a == b {
		return ""
	}
	runes := []rune(t.text)
	if b > len(runes) {
		b = len(runes)
	}
	return string(runes[a:b])
}
func (t *TextInput) handleKey(ev *core.KeyEvent) {
	// A read-only field honours navigation, select-all and copy only:
	// every editing key (deletion, paste, cut, undo, submit) is dropped.
	if t.ReadOnlyEffective() && !readOnlyNavKey(ev) {
		return
	}
	ctrl := ev.Modifiers.Has(core.ModCtrl)
	primary := ev.Modifiers.Primary()
	shift := ev.Modifiers.Has(core.ModShift)
	extend := shift
	mac := core.CurrentPlatform() == core.PlatformMac
	switch {
	// macOS caret keys and Ctrl text keys. These must precede the plain
	// arrow/Backspace/Delete cases, which ignore modifiers other than Ctrl.
	case mac && ev.Modifiers.Has(core.ModMeta) && ev.Key == core.KeyArrowLeft:
		t.moveCaret(t.lineStart(t.caretPos), extend)
	case mac && ev.Modifiers.Has(core.ModMeta) && ev.Key == core.KeyArrowRight:
		t.moveCaret(t.lineEnd(t.caretPos), extend)
	case mac && ev.Modifiers.Has(core.ModMeta) && ev.Key == core.KeyArrowUp:
		t.moveCaret(0, extend)
	case mac && ev.Modifiers.Has(core.ModMeta) && ev.Key == core.KeyArrowDown:
		t.moveCaret(len([]rune(t.text)), extend)
	case mac && ev.Modifiers.Has(core.ModMeta) && ev.Key == core.KeyBackspace:
		if t.hasSelection() {
			t.replaceSelection("")
		} else if ls := t.lineStart(t.caretPos); ls < t.caretPos {
			t.selAnchor = ls
			t.replaceSelection("")
		}
	case mac && ev.Modifiers.Has(core.ModAlt) && ev.Key == core.KeyArrowLeft:
		t.moveCaret(t.prevWordBoundary(t.caretPos), extend)
	case mac && ev.Modifiers.Has(core.ModAlt) && ev.Key == core.KeyArrowRight:
		t.moveCaret(t.nextWordBoundary(t.caretPos), extend)
	case mac && ev.Modifiers.Has(core.ModAlt) && ev.Key == core.KeyBackspace:
		t.deleteWord(-1)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyA:
		t.moveCaret(t.paragraphStart(t.caretPos), extend)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyE:
		t.moveCaret(t.paragraphEnd(t.caretPos), extend)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyB:
		if !extend && t.hasSelection() {
			a, _ := t.SelectionRange()
			t.moveCaretAbs(a, false)
		} else if t.caretPos > 0 {
			// One code point back, snapped to the character it lands in:
			// from inside a cluster the caret stays at its start rather
			// than resting between two of its code points. Ctrl+F is the
			// mirror image and steps a whole character instead.
			t.moveCaretAbs(snapCaretBack(t, t.caretPos), extend)
		}
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyF:
		runes := t.caretRunes()
		if !extend && t.hasSelection() {
			_, b := t.SelectionRange()
			t.moveCaretAbs(b, false)
		} else if t.caretPos < len(runes) {
			// One whole visible character forward, like the right arrow:
			// from inside a cluster the caret steps over the whole
			// character instead of sticking at its start.
			t.moveCaretAbs(caretStepFwd(t), extend)
		}
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyP && t.Multiline:
		t.moveCaretAbs(t.caretAboveBelow(-1), extend)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyN && t.Multiline:
		t.moveCaretAbs(t.caretAboveBelow(+1), extend)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyD:
		t.deleteOne(+1)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyH:
		t.deleteOne(-1)
	case mac && ev.Modifiers == core.ModCtrl && ev.Key == core.KeyK:
		if t.hasSelection() {
			t.replaceSelection("")
		} else if runes := t.caretRunes(); t.caretPos < len(runes) {
			end := t.paragraphEnd(t.caretPos)
			if t.caretPos == end {
				// At a paragraph's end the caret sits on the '\n'.
				end++
			}
			t.selAnchor = end
			t.replaceSelection("")
		}
	case ev.Key == core.KeyBackspace && ctrl:
		t.deleteWord(-1)
	case ev.Key == core.KeyBackspace:
		t.deleteOne(-1)
	case ev.Key == core.KeyDelete && ctrl:
		t.deleteWord(+1)
	case ev.Key == core.KeyDelete:
		t.deleteOne(+1)
	case ev.Key == core.KeyArrowLeft && ctrl:
		t.moveCaret(t.prevWordBoundary(t.caretPos), shift)
	case ev.Key == core.KeyArrowLeft:
		if !shift && t.hasSelection() {
			a, _ := t.SelectionRange()
			t.moveCaretAbs(a, false)
		} else if t.caretPos > 0 {
			// One visible character back: from inside a cluster the
			// caret lands on its start, so it never rests between two
			// of the character's code points.
			t.moveCaretAbs(caretStepBack(t), shift)
		}
	case ev.Key == core.KeyArrowRight && ctrl:
		t.moveCaret(t.nextWordBoundary(t.caretPos), shift)
	case ev.Key == core.KeyArrowRight:
		runes := t.caretRunes()
		if !shift && t.hasSelection() {
			_, b := t.SelectionRange()
			t.moveCaretAbs(b, false)
		} else if t.caretPos < len(runes) {
			// The same rule forward: one whole character.
			t.moveCaretAbs(caretStepFwd(t), shift)
		}
	case ev.Key == core.KeyHome:
		t.moveCaretAbs(t.lineStart(t.caretPos), shift)
	case ev.Key == core.KeyEnd:
		t.moveCaretAbs(t.lineEnd(t.caretPos), shift)
	case ev.Key == core.KeyArrowUp && t.Multiline:
		t.moveCaretAbs(t.caretAboveBelow(-1), shift)
	case ev.Key == core.KeyArrowDown && t.Multiline:
		t.moveCaretAbs(t.caretAboveBelow(+1), shift)
	case ev.Key == core.KeyEnter:
		if t.Multiline && !primary && !(t.SubmitOnEnter && !shift) {
			// Multiline: Enter inserts a newline. Ctrl+Enter still
			// submits so callers can wire a submit button. With
			// SubmitOnEnter, plain Enter submits and the newline
			// moves to Shift+Enter.
			t.replaceSelection("\n")
			ev.Handled = true
		} else {
			t.submitted.Publish(struct{}{})
			ev.Handled = true
		}
	case ev.Key == core.KeyZ && primary && !shift:
		// Local undo. If the stack is empty, leave Handled=false so
		// the event bubbles to the page-level edit.undo command.
		if t.localHistory.CanUndo() {
			t.breakCoalesce()
			t.localHistory.Undo()
			ev.Handled = true
		}
	case ev.Key == core.KeyZ && primary && shift:
		// Ctrl+Shift+Z is the standard alternate redo binding.
		if t.localHistory.CanRedo() {
			t.breakCoalesce()
			t.localHistory.Redo()
			ev.Handled = true
		}
	case ev.Key == core.KeyY && primary:
		if t.localHistory.CanRedo() {
			t.breakCoalesce()
			t.localHistory.Redo()
			ev.Handled = true
		}
	case ev.Key == core.KeyA && primary:
		t.breakCoalesce()
		t.SelectAll()
	case ev.Key == core.KeyC && primary:
		if s := t.SelectedText(); s != "" && !t.Masked() {
			_ = clipboard.SetClipboard(s)
		}
	case ev.Key == core.KeyX && primary:
		if s := t.SelectedText(); s != "" && !t.Masked() {
			_ = clipboard.SetClipboard(s)
			t.breakCoalesce()
			t.replaceSelection("")
		}
	case ev.Key == core.KeyV && primary:
		pev := &PasteImageEvent{}
		t.pasteImagePub.Publish(pev)
		if pev.Consumed {
			return
		}
		s, err := clipboard.GetClipboard()
		if err != nil || s == "" {
			return
		}
		// Paste obeys the same per-rune acceptance rule as typing
		// (acceptsTextInputRune): control characters are dropped and a Number
		// field keeps only what typing would let through. Whitespace the rule
		// drops is not simply deleted — it is replaced, so pasting keeps words
		// apart instead of fusing them:
		//   - Number: whitespace is not an accepted character and is dropped.
		//   - single-line: every run of '\t', '\r', '\n' (in any mix) becomes
		//     one space, with no space added at the very start or end of the
		//     pasted text.
		//   - multiline: '\r\n' and lone '\r' become '\n' (line breaks are
		//     kept); a tab becomes one space (the field cannot hold tabs —
		//     typing rejects them).
		// MaxLength truncation applies after filtering, as before.
		s = t.filterPastedText(s)
		if t.MaxLength > 0 {
			cur := len(t.caretRunes())
			a, b := t.SelectionRange()
			ins := []rune(s)
			projected := cur - (b - a) + len(ins)
			if projected > t.MaxLength {
				// Truncate to fit.
				room := t.MaxLength - (cur - (b - a))
				if room <= 0 {
					return
				}
				if len(ins) > room {
					// Back to the last whole character that fits: a cut
					// inside a cluster would leave half a family emoji,
					// a flag or a combining accent in the value. room
					// counts code points of the pasted text, which is
					// the same thing for the string being cut.
					ins = ins[:render.SnapGrapheme(ins, room)]
				}
				s = string(ins)
			}
		}
		if s != "" {
			t.breakCoalesce()
			t.replaceSelection(s)
			t.breakCoalesce()
		}
	}
}

// readOnlyNavKey reports whether ev is one of the keys a read-only field
// still honours: caret motion (arrows, Home/End, with or without Shift/Ctrl)
// and select-all / copy. Typing is gated in OnTextInput; deletion, paste,
// cut, undo and submit return false here.
func readOnlyNavKey(ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyArrowLeft, core.KeyArrowRight, core.KeyArrowUp, core.KeyArrowDown,
		core.KeyHome, core.KeyEnd:
		return true
	case core.KeyA:
		if ev.Modifiers.Primary() {
			return true
		}
		return core.CurrentPlatform() == core.PlatformMac && ev.Modifiers == core.ModCtrl
	case core.KeyC:
		return ev.Modifiers.Primary()
	case core.KeyE, core.KeyB, core.KeyF, core.KeyP, core.KeyN:
		return core.CurrentPlatform() == core.PlatformMac && ev.Modifiers == core.ModCtrl
	}
	return false
}
func (t *TextInput) hasSelection() bool { return t.selAnchor != t.caretPos }
func (t *TextInput) moveCaret(to int, extend bool) {
	runes := []rune(t.text)
	if to < 0 {
		to = 0
	}
	if to > len(runes) {
		to = len(runes)
	}
	t.moveCaretAbs(to, extend)
}
func (t *TextInput) moveCaretAbs(to int, extend bool) {
	// The target is a code point index and may sit inside a visible
	// character: a word jump, an anchor snap or a hit-test can all hand us
	// one. The caret never paints between two code points of a cluster.
	// (An extend keeps the anchor where the caller put it; it is not a
	// caret position and is not snapped here.)
	runes := t.caretRunes()
	if to > 0 && to < len(runes) {
		to = render.SnapGrapheme(runes, to)
	} else if to < 0 {
		to = 0
	} else if to > len(runes) {
		to = len(runes)
	}
	t.caretPos = to
	if !extend {
		t.selAnchor = to
	}
	t.caretBlink = 0
	// Caret movement (arrow keys, Home/End, word jumps) ends the
	// current typing run.
	t.breakCoalesce()
	t.revealCaretLine()
	t.Repaint()
}

// replaceSelection replaces the current selection (or inserts at the caret
// when none) with s, then collapses the selection to the end of the inserted
// text and fires OnChange when the value actually changed.
//
// Every change is recorded in the local undo history. Consecutive single-
// rune inserts within UndoCoalesceWindow frames coalesce into one undo
// entry (typing-run behavior); the breakCoalesce hooks elsewhere force a
// fresh entry on caret jumps, focus changes, paste, cut, and selection
// changes.
func (t *TextInput) replaceSelection(s string) {
	a, b := t.SelectionRange()
	t.replaceRange(a, b, s)
}

// replaceRange is replaceSelection for the runes [a, b) in place of the
// selection. Undo restores the caret and the selection there were.
func (t *TextInput) replaceRange(a, b int, s string) {
	prevText := t.text
	prevCaret := t.caretPos
	prevAnchor := t.selAnchor
	prevScroll := t.scrollLine

	runes := []rune(prevText)
	if a < 0 {
		a = 0
	}
	if b > len(runes) {
		b = len(runes)
	}
	ins := []rune(s)
	next := make([]rune, 0, len(runes)-(b-a)+len(ins))
	next = append(next, runes[:a]...)
	next = append(next, ins...)
	next = append(next, runes[b:]...)
	newText := string(next)
	if newText == prevText {
		// Pure no-op (empty replace into empty selection): still collapse
		// the selection so the caret position is well-defined. No undo
		// entry — nothing changed.
		t.selAnchor = a + len(ins)
		t.caretPos = t.selAnchor
		return
	}
	t.text = newText
	t.caretPos = a + len(ins)
	t.selAnchor = t.caretPos
	t.caretBlink = 0
	t.clampScrollLine()
	t.revealCaretLine()
	t.syncRevealToggle()
	t.Repaint()
	t.changed.Publish(t.text)

	t.recordEdit(prevText, prevCaret, prevAnchor, prevScroll, s, b-a)
}

// recordEdit pushes (or coalesces) an undo entry for an edit that has
// already been applied to the widget's fields. prev* are the pre-edit
// state. insertedLen is the rune-count of the just-inserted text;
// removedLen is the rune-count of the replaced selection. Together
// they determine whether the edit qualifies as a typing-run keystroke
// (single-rune insert, no removal).
func (t *TextInput) recordEdit(prevText string, prevCaret, prevAnchor, prevScroll int, inserted string, removedLen int) {
	if t.localHistory == nil {
		return
	}
	insRunes := []rune(inserted)
	insLen := len(insRunes)
	// A "typing-run" keystroke is one that inserts exactly one
	// printable rune and removes nothing. Anything else (paste,
	// delete, replace-selection) breaks the run.
	isTypingRun := insLen == 1 && removedLen == 0 && insRunes[0] != '\n'

	withinWindow := false
	if t.runActive {
		window := theme.Active().Tokens.UndoCoalesceWindow
		if window <= 0 {
			window = 30
		}
		if t.frameTick-t.lastEditTick <= window {
			withinWindow = true
		}
	}

	if isTypingRun && withinWindow {
		// Coalesce: replace top-of-stack with an inverse that takes
		// the current (post-edit) state back to runStart.
		t.localHistory.ReplaceTop(&opSetText{
			target:     t,
			text:       t.runStartText,
			caret:      t.runStartCaret,
			anchor:     t.runStartAnchor,
			scrollLine: t.runStartScrollLine,
		})
		t.lastEditTick = t.frameTick
		return
	}

	// Fresh entry: push the inverse of the just-applied change.
	t.localHistory.Push(&opSetText{
		target:     t,
		text:       prevText,
		caret:      prevCaret,
		anchor:     prevAnchor,
		scrollLine: prevScroll,
	})
	t.runStartText = prevText
	t.runStartCaret = prevCaret
	t.runStartAnchor = prevAnchor
	t.runStartScrollLine = prevScroll
	t.runActive = isTypingRun // only typing runs are coalescable
	t.lastEditTick = t.frameTick
}

// deleteOne deletes one visible character in dir (-1 backspace, +1 delete)
// when there is no selection. With a selection, both directions just delete
// the selection. Backspace walks back a whole grapheme cluster like Delete
// walks forward one, so a family emoji or a flag goes in a single keystroke.
func (t *TextInput) deleteOne(dir int) {
	if t.hasSelection() {
		t.replaceSelection("")
		return
	}
	runes := t.caretRunes()
	if dir < 0 {
		if t.caretPos <= 0 {
			return
		}
		t.selAnchor = render.PrevGrapheme(runes, t.caretPos)
	} else {
		if t.caretPos >= len(runes) {
			return
		}
		t.selAnchor = render.NextGrapheme(runes, t.caretPos)
	}
	t.replaceSelection("")
}

// deleteWord deletes from the caret to the next word boundary in dir.
func (t *TextInput) deleteWord(dir int) {
	if t.hasSelection() {
		t.replaceSelection("")
		return
	}
	if dir < 0 {
		t.selAnchor = t.prevWordBoundary(t.caretPos)
	} else {
		t.selAnchor = t.nextWordBoundary(t.caretPos)
	}
	t.replaceSelection("")
}

// prevWordBoundary returns the rune index of the start of the word ending at
// from. It first skips whitespace to the left of from, then skips word
// characters, mirroring the Ctrl+Left convention on every desktop OS.
func (t *TextInput) prevWordBoundary(from int) int {
	runes := []rune(t.text)
	i := from
	if i > len(runes) {
		i = len(runes)
	}
	for i > 0 && isWordSep(runes[i-1]) {
		i--
	}
	for i > 0 && !isWordSep(runes[i-1]) {
		i--
	}
	return render.SnapGrapheme(runes, i)
}

// nextWordBoundary returns the rune index just past the word starting at
// from. It skips word characters, then trailing whitespace, mirroring
// Ctrl+Right.
func (t *TextInput) nextWordBoundary(from int) int {
	runes := []rune(t.text)
	i := from
	if i < 0 {
		i = 0
	}
	for i < len(runes) && !isWordSep(runes[i]) {
		i++
	}
	for i < len(runes) && isWordSep(runes[i]) {
		i++
	}
	// A boundary inside a visible character moves forward past it, so the
	// word step always makes progress and never ends inside a cluster.
	if sn := render.SnapGrapheme(runes, i); sn < i {
		i = render.NextGrapheme(runes, sn)
	}
	return i
}
func isWordSep(r rune) bool {
	return unicode.IsSpace(r) || (unicode.IsPunct(r) && r != '_')
}

// lineStart returns the rune index of the first rune on the line that
// contains pos. Walks backward from pos to the previous '\n' (or 0).
// Multiline fields laid out at a known width answer the painted (wrapped)
// row instead, so Home lands at the row start the caret visibly sits on.
func (t *TextInput) lineStart(pos int) int {
	if lines, total, ok := t.wrappedLinesNow(); ok {
		return lineStartVisual(lines, total, pos)
	}
	return t.paragraphStart(pos)
}

// lineEnd returns the rune index of the last rune on the line that
// contains pos (the position of the trailing '\n', or len when on the
// last line). Multiline fields laid out at a known width answer the painted
// (wrapped) row instead, so End lands past the last visible glyph.
func (t *TextInput) lineEnd(pos int) int {
	if lines, total, ok := t.wrappedLinesNow(); ok {
		return lineEndVisual(lines, total, pos)
	}
	return t.paragraphEnd(pos)
}

// paragraphStart walks back from pos to the previous '\n' (or 0): the start
// of the \n-separated paragraph Cocoa's Ctrl+A/K commands operate on, even
// when the paragraph is painted across several wrapped rows. The result is
// snapped to a character boundary: a paragraph break inside a cluster
// (there is none in practice, but the walk is rune-by-rune) stays whole.
func (t *TextInput) paragraphStart(pos int) int {
	runes := t.caretRunes()
	if pos > len(runes) {
		pos = len(runes)
	}
	i := pos
	for i > 0 && runes[i-1] != '\n' {
		i--
	}
	return render.SnapGrapheme(runes, i)
}

// paragraphEnd walks forward from pos to the next '\n' (or len): the index
// of the paragraph's trailing '\n', or the end of the text.
func (t *TextInput) paragraphEnd(pos int) int {
	runes := t.caretRunes()
	if pos < 0 {
		pos = 0
	}
	i := pos
	for i < len(runes) && runes[i] != '\n' {
		i++
	}
	return i
}
