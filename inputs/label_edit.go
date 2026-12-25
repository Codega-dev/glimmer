package inputs

import (
	"image"
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// labelEditGate is the per-label validation seam behind SetEditCheck: the
// check CommitEdit runs, the refusal message it recorded, and the hook that
// reports a message change to the owner. It hangs off the Label (lazily, so
// a label that never validates carries one nil pointer) and dies with it, so
// a pruned cell never pins its check, or through the message callback its
// Tree.
//
// **invariant:** a nil check means no validation — CommitEdit behaves as it
// did before SetEditCheck existed.
type labelEditGate struct {
	check func(text string) (msg string, ok bool)
	msg   string
	onMsg func()
}

// editGate returns the label's gate, creating it when create is set. Nil
// when the label has no gate and create is false.
func editGate(l *Label, create bool) *labelEditGate {
	if l.gate == nil && create {
		l.gate = &labelEditGate{}
	}
	return l.gate
}

// setEditGateMsg records the refusal message, reporting the change through
// the Tree-installed callback so the Tree re-lays the message box and
// repaints. Fires the callback only when the message actually changed;
// always repaints the label itself. No-op on the gate when the label has none.
func setEditGateMsg(l *Label, msg string) {
	g := l.gate
	if g == nil {
		l.Repaint()
		return
	}
	changed := g.msg != msg
	g.msg = msg
	if changed && g.onMsg != nil {
		g.onMsg()
	}
	l.Repaint()
}

// clearEditGateMsg drops a recorded refusal message, reporting the change
// the same way. No-op when no message is recorded.
func clearEditGateMsg(l *Label) {
	if l.gate == nil || l.gate.msg == "" {
		return
	}
	setEditGateMsg(l, "")
}

// discardEditGate drops the label's gate entirely. The Tree calls it for
// every cell widget it evicts from its cache on column invalidation, so an
// evicted cell keeps neither its check nor its Tree callback.
func discardEditGate(l *Label) {
	l.gate = nil
}

// SetEditCheck installs the validation CommitEdit runs before publishing:
// fn sees the full commit text (buffer plus any multi-line tail) and
// returns the refusal message with ok == false, or ok == true to commit.
// A refused commit stays in edit mode, records the message (see
// EditMessage) and publishes nothing, so Enter on a refused value keeps
// the editor open. Nil removes the check and restores unvalidated commits.
func (l *Label) SetEditCheck(fn func(text string) (msg string, ok bool)) {
	if fn == nil {
		discardEditGate(l)
		return
	}
	editGate(l, true).check = fn
}

// EditMessage returns the refusal message the last CommitEdit recorded
// ("" when the last commit succeeded, nothing was attempted, or the edit
// was cancelled). The Tree paints it under the editing cell while set.
func (l *Label) EditMessage() string {
	if l.gate != nil {
		return l.gate.msg
	}
	return ""
}

// setEditMessageCallback installs the hook that fires whenever the
// refusal message changes (set, replaced or cleared), so the owner can
// re-lay the message box and repaint. Unset by SetEditCheck(nil) through
// discardEditGate. Same package only: the Tree is the sole installer.
func setEditMessageCallback(l *Label, fn func()) {
	editGate(l, true).onMsg = fn
}

// SetEditable toggles in-place edit-on-double-click. When b is true the
// label also becomes Focusable so the click that initiates editing routes
// keyboard focus here, and wires the double-click handler that calls
// BeginEdit. When false, any in-progress edit is cancelled and the
// double-click handler is cleared.
//
// Direct field assignment to l.Editable still compiles but does not flip
// Focusable or wire the handler — prefer this method. Edit mode is
// intended for host-driven authoring; production renders
// typically leave Editable false.
//
// Editable and Selectable are independent: both may be true simultaneously.
// Focusable is cleared only when both are false.
func (l *Label) SetEditable(b bool) {
	l.Editable = b
	if b {
		l.Focusable = true
		l.OnDoubleClick = func(ev *core.MouseEvent) {
			if ev.Button != core.MouseButtonLeft {
				return
			}
			l.BeginEdit()
			ev.Handled = true
		}
		return
	}
	if l.editing {
		l.CancelEdit()
	}
	l.OnDoubleClick = nil
	// Only clear Focusable when Selectable isn't keeping it alive.
	if !l.Selectable {
		l.Focusable = false
	}
}

// SetEditValue sets the raw value the next BeginEdit seeds its buffer
// from. A label that never sets one edits Text, as before. A host that
// shows a formatted Text — a tree cell rendering a timestamp as
// "Oct 27, 2025" — sets the underlying value here so the edit box
// starts from the raw string and an unchanged commit writes it back
// instead of the display form. An empty string is a real value, not
// "unset": clearing the seam is ClearEditValue. Display is untouched:
// Text keeps painting until an edit commits.
func (l *Label) SetEditValue(s string) {
	l.editValue = s
	l.hasEditValue = true
}

// EditValue returns the raw value BeginEdit seeds from, or "" when no
// edit value is set (meaning the label edits Text). Note "" is
// ambiguous by design: a set-but-empty value also reads as "". Use
// HasEditValue when the distinction matters.
func (l *Label) EditValue() string {
	if !l.hasEditValue {
		return ""
	}
	return l.editValue
}

// HasEditValue reports whether SetEditValue installed a raw edit value
// (even an empty one). BeginEdit seeds from it when true, from Text
// when false.
func (l *Label) HasEditValue() bool { return l.hasEditValue }

// ClearEditValue removes the raw edit value, restoring "edit Text".
// A host calls it when the formatted display converges back onto the
// raw text so a stale override can't shadow a later value.
func (l *Label) ClearEditValue() {
	l.editValue = ""
	l.hasEditValue = false
}

// IsEditing reports whether the label is currently in edit mode.
func (l *Label) IsEditing() bool { return l.editing }

// SubscribeEdited registers fn to fire on every commit (CommitEdit /
// Enter / blur). Returns a handle that removes the subscription when
// called. CancelEdit and Escape do NOT publish — the buffer is
// discarded.
func (l *Label) SubscribeEdited(fn func(string)) func() {
	return l.editedPub.Subscribe(fn)
}

// BeginEdit enters edit mode: copies the edit value (or Text when none
// is set) into the edit buffer, parks
// the caret at the end, wires the per-edit input handlers, and
// repaints. No-op when already editing or when Editable is false (the
// gate prevents stray BeginEdit calls from accidentally entering edit
// mode on a non-editable label).
//
// A non-wrapping label with multi-line Text edits only its first line —
// the same line the collapsed display shows. The remainder is held aside
// and re-joined verbatim on commit (see editTail); loading it into the
// single-line buffer would overstrike every line at one baseline and let
// a blur-commit flatten the value.
func (l *Label) BeginEdit() {
	if len(l.Runs) > 0 {
		return
	}
	if l.editing || !l.Editable || core.EffectiveAccess(l) == core.AccessRead {
		return
	}
	l.editing = true
	clearEditGateMsg(l)
	// The buffer seeds from the edit value when one is set, from Text
	// otherwise. The multi-line tail logic applies to the same string:
	// a non-wrapping label edits only its first line either way.
	line := l.Text
	if l.hasEditValue {
		line = l.editValue
	}
	l.editTail = ""
	if !l.wrapActive() {
		if i := strings.IndexAny(line, "\r\n"); i >= 0 {
			line, l.editTail = line[:i], line[i:]
		}
	}
	l.editBuf = []rune(line)
	l.editCursor = len(l.editBuf)
	l.selectAll = true
	l.OnTextInput = func(r rune) {
		// Drop control runes that the dispatcher might forward (NUL,
		// BEL, etc.) — a literal newline / tab inside a Label is almost
		// never wanted in this minimal editor.
		if r < 0x20 {
			return
		}
		// Select-all mode (set on BeginEdit): a printable keystroke
		// replaces the entire buffer — "double-click to rename, type
		// to replace" is the pattern users expect.
		if l.selectAll {
			l.editBuf = l.editBuf[:0]
			l.editCursor = 0
			l.selectAll = false
		}
		left := append([]rune{}, l.editBuf[:l.editCursor]...)
		right := append([]rune{}, l.editBuf[l.editCursor:]...)
		l.editBuf = append(append(left, r), right...)
		l.editCursor++
		l.Repaint()
	}
	l.OnKeyDown = func(ev *core.KeyEvent) {
		if !l.editing {
			return
		}
		// Clipboard shortcuts run before the plain-key switch so a Ctrl+V
		// (which produces no text-input rune) still inserts. Copy/cut only
		// act on the select-all state — the minimal editor has no arbitrary
		// range selection — matching the "double-click to rename" model.
		if ev.Modifiers.Primary() {
			switch ev.Key {
			case core.KeyV:
				l.pasteFromClipboard()
				ev.Handled = true
				return
			case core.KeyC:
				if l.selectAll && len(l.editBuf) > 0 {
					_ = clipboard.SetClipboard(string(l.editBuf))
				}
				ev.Handled = true
				return
			case core.KeyX:
				if l.selectAll && len(l.editBuf) > 0 {
					_ = clipboard.SetClipboard(string(l.editBuf))
					l.editBuf = l.editBuf[:0]
					l.editCursor = 0
					l.selectAll = false
					l.Repaint()
				}
				ev.Handled = true
				return
			case core.KeyA:
				l.selectAll = true
				l.Repaint()
				ev.Handled = true
				return
			}
		}
		switch ev.Key {
		case core.KeyEnter, core.KeyKPEnter:
			l.CommitEdit()
			ev.Handled = true
		case core.KeyEscape:
			l.CancelEdit()
			ev.Handled = true
		case core.KeyBackspace:
			// In select-all mode Backspace clears the whole buffer
			// (mirrors text-input convention: Backspace on a selection
			// removes the selection).
			if l.selectAll {
				l.editBuf = l.editBuf[:0]
				l.editCursor = 0
				l.selectAll = false
				l.Repaint()
			} else if l.editCursor > 0 {
				l.editBuf = append(l.editBuf[:l.editCursor-1], l.editBuf[l.editCursor:]...)
				l.editCursor--
				l.Repaint()
			}
			ev.Handled = true
		case core.KeyDelete:
			if l.selectAll {
				l.editBuf = l.editBuf[:0]
				l.editCursor = 0
				l.selectAll = false
				l.Repaint()
			} else if l.editCursor < len(l.editBuf) {
				l.editBuf = append(l.editBuf[:l.editCursor], l.editBuf[l.editCursor+1:]...)
				l.Repaint()
			}
			ev.Handled = true
		case core.KeyArrowLeft:
			// Arrow keys collapse a select-all to the leading edge — the
			// user moved the caret, so the "type replaces" intent is
			// done.
			if l.selectAll {
				l.selectAll = false
				l.editCursor = 0
			} else if l.editCursor > 0 {
				l.editCursor--
			}
			l.Repaint()
			ev.Handled = true
		case core.KeyArrowRight:
			if l.selectAll {
				l.selectAll = false
				l.editCursor = len(l.editBuf)
			} else if l.editCursor < len(l.editBuf) {
				l.editCursor++
			}
			l.Repaint()
			ev.Handled = true
		case core.KeyHome:
			l.selectAll = false
			l.editCursor = 0
			l.Repaint()
			ev.Handled = true
		case core.KeyEnd:
			l.selectAll = false
			l.editCursor = len(l.editBuf)
			l.Repaint()
			ev.Handled = true
		}
	}
	l.OnFocus = func(ev *core.FocusEvent) {
		// Focus loss while editing commits — matches the "click away to
		// save" pattern users expect from inline rename affordances and
		// mirrors TextInput's blur behaviour. A value the check refuses
		// instead cancels: the value reverts, the message clears, and no
		// editor is left open without focus.
		if !ev.Gained && l.editing {
			if g := editGate(l, false); g != nil && g.check != nil {
				if _, ok := g.check(string(l.editBuf) + l.editTail); !ok {
					l.CancelEdit()
					return
				}
			}
			l.CommitEdit()
		}
	}
	l.Repaint()
}

// pasteFromClipboard inserts the clipboard's text at the caret, replacing
// the buffer first when in select-all mode (so "double-click, Ctrl+V"
// replaces). A Label is single-line, so line breaks and tabs are stripped
// from the pasted text — matching TextInput's single-line paste.
// No-op when the clipboard is empty or no adapter is installed.
func (l *Label) pasteFromClipboard() {
	s, err := clipboard.GetClipboard()
	if err != nil || s == "" {
		return
	}
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, s)
	if s == "" {
		return
	}
	if l.selectAll {
		l.editBuf = l.editBuf[:0]
		l.editCursor = 0
		l.selectAll = false
	}
	ins := []rune(s)
	left := append([]rune{}, l.editBuf[:l.editCursor]...)
	right := append([]rune{}, l.editBuf[l.editCursor:]...)
	l.editBuf = append(append(left, ins...), right...)
	l.editCursor += len(ins)
	l.Repaint()
}

// CommitEdit copies the edit buffer into Text — re-attaching the unedited
// remainder of a multi-line value (editTail) — exits edit mode, and fires
// the Edited publisher with the full new text. No-op when not editing.
//
// When a check is installed (see SetEditCheck) it runs first on the full
// commit text: a refusal keeps the label in edit mode, records the message
// and publishes nothing — Enter on a refused value therefore keeps the
// editor open. A successful commit clears any recorded message. Focus loss
// on a refused value does not reach here (the focus handler cancels
// instead); Escape cancels through CancelEdit, which also clears.
func (l *Label) CommitEdit() {
	if !l.editing {
		return
	}
	newText := string(l.editBuf) + l.editTail
	if g := editGate(l, false); g != nil && g.check != nil {
		if msg, ok := g.check(newText); !ok {
			setEditGateMsg(l, msg)
			return
		}
	}
	clearEditGateMsg(l)
	l.Text = newText
	l.exitEdit()
	l.editedPub.Publish(newText)
}

// CancelEdit exits edit mode without writing to Text or firing the
// Edited publisher, clearing any recorded refusal message. No-op when not
// editing.
func (l *Label) CancelEdit() {
	if !l.editing {
		return
	}
	clearEditGateMsg(l)
	l.exitEdit()
}

// exitEdit clears edit state and unwires the per-edit handlers so the
// label returns to its non-editing behaviour. Called by CommitEdit and
// CancelEdit; never call directly.
//
// When Selectable is also enabled, the selection handlers are restored
// rather than nil-ed so that read-only text selection resumes immediately
// after the edit commits or cancels.
func (l *Label) exitEdit() {
	l.editing = false
	l.editBuf = nil
	l.editTail = ""
	l.editCursor = 0
	l.selectAll = false
	if l.Selectable {
		// Restore selection handlers; they were overwritten by BeginEdit.
		l.wireSelectionHandlers()
	} else {
		l.OnTextInput = nil
		l.OnKeyDown = nil
		l.OnFocus = nil
	}
	l.Repaint()
}

// drawCaret paints a 1dp vertical bar at the cursor position. Called
// from Draw immediately after the text is rendered, only when editing.
// textStartX is the x where the rendered text begins (after icon +
// padding); maxX is the right content edge; baselineY is the same
// baseline passed to DrawUIText.
//
// When selectAll is set (the BeginEdit "select all" state), paints a
// translucent tint of the text color behind the whole buffer instead
// of the caret — the next printable key or Backspace replaces the
// buffer. Skipped when the text color isn't an RGBA (no themed tint
// to derive — the caret path still runs).
func (l *Label) drawCaret(layer canvas.Surface, textStartX, maxX, baselineY int, col color.Color) {
	if !l.editing {
		return
	}
	h := render.UITextHeight
	y := baselineY - h + 2
	if l.selectAll && len(l.editBuf) > 0 {
		if rc, ok := col.(color.RGBA); ok {
			w := l.textWidth(string(l.editBuf))
			rc = render.WithOpacity(rc, render.SelectionWashOpacity)
			layer.FillRect(image.Rect(textStartX, y, textStartX+w, y+h), rc)
		}
		return
	}
	pre := string(l.editBuf[:l.editCursor])
	px := textStartX + l.textWidth(pre)
	// Keep the 1px bar within the right content edge — the end-of-text
	// caret would otherwise land past the drawable area and vanish, so
	// the caret looked missing whenever it sat after the last character.
	if px > maxX-1 {
		px = maxX - 1
	}
	if px < textStartX {
		px = textStartX
	}
	layer.FillRect(image.Rect(px, y, px+caretWidth, y+h), col)
}

// caretWidth is the on-screen width of the edit caret in pixels. A 2dp bar
// (vs a hairline 1px) stays legible against text at typical UI sizes — the
// "I can't see my cursor" fix.
const caretWidth = 2
