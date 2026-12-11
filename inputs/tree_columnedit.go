package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// BeginColumnRename enters in-place rename mode for the column at idx:
// copies Columns[idx].Title into the edit buffer, parks the caret at the
// end (with the whole title "selected" so type-to-replace works), and
// wires per-edit OnTextInput / OnKeyDown / OnFocus handlers. No-op when
// idx is out of range or Designer.OnColumnRename is nil. When already
// editing a different column, the in-flight rename is committed first
// so the user can hop column-to-column with successive double-clicks.
func (tt *Tree) BeginColumnRename(idx int) {
	if !tt.designerColumnRenamePub.HasSubscribers() {
		return
	}
	if idx < 0 || idx >= len(tt.columns) {
		return
	}
	// A hidden title is not renamed: the header paints no word to
	// double-click, so there is nothing to edit in place.
	if tt.columns[idx].HideTitle {
		return
	}
	if tt.editCol == idx {
		return
	}
	if tt.editCol >= 0 {
		// User double-clicked a different header while renaming this
		// one. Commit-and-switch so the in-flight title isn't dropped
		// and the new column enters edit mode immediately.
		tt.CommitColumnRename()
	}
	tt.editCol = idx
	tt.editBuf = []rune(tt.columns[idx].Title)
	tt.editCursor = len(tt.editBuf)
	tt.selectAll = true
	tt.OnTextInput = func(r rune) {
		// Drop control runes — a tab / newline inside a column title is
		// almost certainly not what the user means.
		if r < 0x20 {
			return
		}
		// Select-all mode: a printable keystroke replaces the entire
		// title — "double-click to rename, type to replace".
		if tt.selectAll {
			tt.editBuf = tt.editBuf[:0]
			tt.editCursor = 0
			tt.selectAll = false
		}
		left := append([]rune{}, tt.editBuf[:tt.editCursor]...)
		right := append([]rune{}, tt.editBuf[tt.editCursor:]...)
		tt.editBuf = append(append(left, r), right...)
		tt.editCursor++
		tt.RepaintSelf()
	}
	tt.OnKeyDown = tt.handleColumnRenameKey
	tt.OnFocus = func(ev *core.FocusEvent) {
		// Focus loss while editing commits — matches the "click away to
		// save" pattern users expect from inline rename affordances.
		if !ev.Gained && tt.editCol >= 0 {
			tt.CommitColumnRename()
		}
	}
	tt.RepaintSelf()
}

// CommitColumnRename writes the edit buffer into Columns[editCol].Title,
// fires Designer.OnColumnRename, and exits rename mode. No-op when not
// renaming.
func (tt *Tree) CommitColumnRename() {
	if tt.editCol < 0 {
		return
	}
	idx := tt.editCol
	newTitle := string(tt.editBuf)
	tt.columns[idx].Title = newTitle
	tt.staleColumnWidths()
	tt.exitColumnRename()
	tt.designerColumnRenamePub.Publish(DesignerColumnRenameEvent{Col: idx, Title: newTitle})
}

// CancelColumnRename exits rename mode without writing back or firing
// the hook. No-op when not renaming.
func (tt *Tree) CancelColumnRename() {
	if tt.editCol < 0 {
		return
	}
	tt.exitColumnRename()
}

// exitColumnRename clears rename state and restores the normal key
// handler (tt.handleKey) so arrow-key navigation works again. Called by
// Commit / Cancel; never call directly.
func (tt *Tree) exitColumnRename() {
	tt.editCol = -1
	tt.editBuf = nil
	tt.editCursor = 0
	tt.selectAll = false
	tt.OnTextInput = nil
	tt.OnKeyDown = tt.handleKey
	tt.OnFocus = nil
	tt.RepaintSelf()
}

// handleColumnRenameKey is the OnKeyDown handler installed while a
// column-header rename is in progress. It owns Enter / Escape /
// Backspace / Delete / Arrow / Home / End and otherwise no-ops — row
// navigation is suppressed for the duration of the rename.
func (tt *Tree) handleColumnRenameKey(ev *core.KeyEvent) {
	if tt.editCol < 0 {
		return
	}
	switch ev.Key {
	case core.KeyEnter, core.KeyKPEnter:
		tt.CommitColumnRename()
		ev.Handled = true
	case core.KeyEscape:
		tt.CancelColumnRename()
		ev.Handled = true
	case core.KeyBackspace:
		// Select-all: Backspace clears the whole title — convention
		// matches "delete selection on Backspace" in text
		if tt.selectAll {
			tt.editBuf = tt.editBuf[:0]
			tt.editCursor = 0
			tt.selectAll = false
			tt.RepaintSelf()
		} else if tt.editCursor > 0 {
			tt.editBuf = append(tt.editBuf[:tt.editCursor-1], tt.editBuf[tt.editCursor:]...)
			tt.editCursor--
			tt.RepaintSelf()
		}
		ev.Handled = true
	case core.KeyDelete:
		if tt.selectAll {
			tt.editBuf = tt.editBuf[:0]
			tt.editCursor = 0
			tt.selectAll = false
			tt.RepaintSelf()
		} else if tt.editCursor < len(tt.editBuf) {
			tt.editBuf = append(tt.editBuf[:tt.editCursor], tt.editBuf[tt.editCursor+1:]...)
			tt.RepaintSelf()
		}
		ev.Handled = true
	case core.KeyArrowLeft:
		// Arrow keys collapse a select-all to the leading edge — the
		// user moved the caret, the "type replaces" intent is done.
		if tt.selectAll {
			tt.selectAll = false
			tt.editCursor = 0
		} else if tt.editCursor > 0 {
			tt.editCursor--
		}
		tt.RepaintSelf()
		ev.Handled = true
	case core.KeyArrowRight:
		if tt.selectAll {
			tt.selectAll = false
			tt.editCursor = len(tt.editBuf)
		} else if tt.editCursor < len(tt.editBuf) {
			tt.editCursor++
		}
		tt.RepaintSelf()
		ev.Handled = true
	case core.KeyHome:
		tt.selectAll = false
		tt.editCursor = 0
		tt.RepaintSelf()
		ev.Handled = true
	case core.KeyEnd:
		tt.selectAll = false
		tt.editCursor = len(tt.editBuf)
		tt.RepaintSelf()
		ev.Handled = true
	}
}

// IsEditingColumn reports whether the header for col is in rename mode.
// Returns false when col < 0 or no rename is in progress. Used by Draw
// to swap the title text for the edit buffer and to paint a caret.
func (tt *Tree) IsEditingColumn(col int) bool {
	return tt.editCol >= 0 && tt.editCol == col
}
