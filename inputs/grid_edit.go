package inputs

import (
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// GridEdge identifies an edge of the grid, used when a cell cursor enters
// or exits the table.
type GridEdge int

const (
	GridEdgeTop GridEdge = iota
	GridEdgeBottom
	GridEdgeLeft
	GridEdgeRight
)

// SetCellCursor moves the cell cursor to (row, col), clamped into range. Any
// in-progress cell edit at the old cursor is committed first.
func (tt *Tree) SetCellCursor(row, col int) {
	tt.commitGridEdit()
	rows, cols := len(tt.visible), len(tt.columns)
	if rows == 0 || cols == 0 {
		tt.cursorRow, tt.cursorCol = -1, -1
		return
	}
	tt.cursorRow = render.ClampInt(row, 0, rows-1)
	tt.cursorCol = render.ClampInt(col, 0, cols-1)
	tt.scrollCursorColumnIntoView()
	tt.Repaint()
}

// scrollCursorColumnIntoView moves a grid that scrolls sideways just far
// enough to show the cell cursor's column, its left edge first.
func (tt *Tree) scrollCursorColumnIntoView() {
	if !tt.showHBar || tt.cursorCol < tt.frozenCount() {
		return
	}
	widths := tt.columnWidths()
	view := tt.bodyViewport()
	left, right := max(view.X, tt.frozenEdge(widths)), view.Right()-tt.trailingReserveW()
	x := tt.columnLeftW(widths, tt.cursorCol)
	dx := min(max(x+widths[tt.cursorCol]-right, 0), x-left)
	if x < left {
		dx = x - left
	}
	if dx != 0 {
		tt.ScrollBy(dx, 0)
	}
}

// GridEnter places the cell cursor as if the document caret entered the
// table from edge. Used by the editor's focus-handoff: entering from the top
// lands on the first row, from the bottom on the last.
func (tt *Tree) GridEnter(edge GridEdge) {
	rows, cols := len(tt.visible), len(tt.columns)
	if rows == 0 || cols == 0 {
		return
	}
	switch edge {
	case GridEdgeBottom:
		tt.SetCellCursor(rows-1, 0)
	case GridEdgeLeft:
		tt.SetCellCursor(0, cols-1)
	default: // GridEdgeTop, GridEdgeRight
		tt.SetCellCursor(0, 0)
	}
}

// cursorCell returns the GridCellEditor at the cell cursor, or nil when
// the cursor is unset/out of range or the cell takes no grid edit: a
// default Label cell is adapted, a CellFor cell that implements
// GridCellEditor edits itself, and anything else (a Button, Link or Chat
// cell) stays nil, as before.
func (tt *Tree) cursorCell() GridCellEditor {
	if tt.cursorRow < 0 || tt.cursorRow >= len(tt.visible) {
		return nil
	}
	if tt.cursorCol < 0 || tt.cursorCol >= len(tt.columns) {
		return nil
	}
	switch cell := tt.cellFor(tt.visible[tt.cursorRow], tt.cursorCol).(type) {
	case *Label:
		return labelGridCell{cell}
	case GridCellEditor:
		return cell
	}
	return nil
}

// commitGridEdit commits an in-progress edit on the cursor cell, if any.
func (tt *Tree) commitGridEdit() {
	if cell := tt.cursorCell(); cell != nil && cell.IsEditing() {
		cell.CommitEdit()
	}
}

// fireGridExit commits any open edit and reports a cursor move that left the
// grid through edge.
func (tt *Tree) fireGridExit(edge GridEdge) {
	tt.commitGridEdit()
	tt.gridExitPub.Publish(edge)
}

// moveCursor shifts the cell cursor by (dr, dc); a move off the grid fires
// OnGridExit instead.
func (tt *Tree) moveCursor(dr, dc int) {
	if tt.cursorRow < 0 {
		tt.SetCellCursor(0, 0)
		return
	}
	nr, nc := tt.cursorRow+dr, tt.cursorCol+dc
	switch {
	case nr < 0:
		tt.fireGridExit(GridEdgeTop)
	case nr >= len(tt.visible):
		tt.fireGridExit(GridEdgeBottom)
	case nc < 0:
		tt.fireGridExit(GridEdgeLeft)
	case nc >= len(tt.columns):
		tt.fireGridExit(GridEdgeRight)
	default:
		tt.SetCellCursor(nr, nc)
	}
}

// moveCursorTab advances the cell cursor one cell in row-major order
// (shift = reverse). Tab past the last cell appends a new empty row;
// Shift+Tab past the first cell exits through the top edge.
func (tt *Tree) moveCursorTab(shift bool) {
	tt.commitGridEdit()
	rows, cols := len(tt.visible), len(tt.columns)
	if rows == 0 || cols == 0 {
		return
	}
	r, c := tt.cursorRow, tt.cursorCol
	if r < 0 {
		tt.SetCellCursor(0, 0)
		return
	}
	if shift {
		if c--; c < 0 {
			c = cols - 1
			r--
		}
		if r < 0 {
			tt.fireGridExit(GridEdgeTop)
			return
		}
		tt.SetCellCursor(r, c)
		return
	}
	if c++; c >= cols {
		c = 0
		r++
	}
	if r >= rows {
		tt.appendGridRow()
		r = len(tt.visible) - 1
		c = 0
	}
	tt.SetCellCursor(r, c)
}

// appendGridRow adds an empty body row through the active mutator and
// refreshes the visible list. The static built-in appends to root.Children
// (the original behaviour); a source-backed tree routes to its host mutator.
func (tt *Tree) appendGridRow() {
	if tt.accessRead() {
		return
	}
	if m := tt.activeMutator(); m != nil {
		m.InsertRow(nil, nil)
	}
}

// clearCursorCell empties the text of the cell under the cursor.
func (tt *Tree) clearCursorCell() {
	if tt.accessRead() {
		return
	}
	if tt.cursorRow < 0 || tt.cursorRow >= len(tt.visible) {
		return
	}
	node := tt.visible[tt.cursorRow]
	writeCellText(node, tt.cursorCol, "")
	if cell := tt.cursorCell(); cell != nil {
		if lc, ok := cell.(labelGridCell); ok {
			// Clearing empties both the display and the raw edit value —
			// leaving a stale edit value would resurrect the old raw text
			// on the next edit.
			lc.Label.Text = ""
			lc.Label.ClearEditValue()
			lc.Label.Repaint()
		} else {
			// A non-Label cell rebuilds from the node value on the next
			// cellFor, so drop the cached widget that still paints the
			// text just cleared.
			tt.invalidateCellCache()
		}
	}
	tt.publishCellEdited(node, tt.cursorCol, "")
	tt.announceRows(RowsUpdated, "", tt.levelOf(node), node)
	tt.Repaint()
}

// beginCursorEdit enters edit mode on the cursor cell without forwarding a
// rune — used by double-click. Type-to-edit goes through gridHandleTextInput.
func (tt *Tree) beginCursorEdit() {
	if tt.accessRead() {
		return
	}
	if cell := tt.cursorCell(); cell != nil && !cell.IsEditing() {
		cell.BeginEdit()
		tt.Repaint()
	}
}

// BeginCellEdit starts editing the cell under the cursor without
// forwarding a rune, as a double-click does. With the cursor unset or on
// a cell that takes no grid edit it does nothing. In a Tree without GridEdit
// the cell takes the focus, as it does from the double-click: nothing passes
// what is typed on to it.
func (tt *Tree) BeginCellEdit() {
	if tt.accessRead() {
		return
	}
	if cell, ok := tt.cursorCell().(labelGridCell); ok && cell.Editable && !tt.GridEdit {
		dispatch.SetFocus(cell.Label) // first: a Tree that loses the focus ends an open edit
	}
	tt.beginCursorEdit()
}

// gridHandleKey processes a key for the cell cursor. Returns true when it
// consumed the event. Called from handleKey when GridEdit is set.
func (tt *Tree) gridHandleKey(ev *core.KeyEvent) bool {
	if !tt.GridEdit {
		return false
	}
	if tt.accessRead() {
		// Cursor moves and copy keep working; edits, clears, paste and
		// row-append do not. Tab goes on to the next widget: a reader has no
		// other way out of the grid.
		switch ev.Key {
		case core.KeyTab:
			return false
		case core.KeyArrowLeft, core.KeyArrowRight, core.KeyArrowUp, core.KeyArrowDown,
			core.KeyHome, core.KeyEnd:
			if ev.Key == core.KeyArrowLeft || ev.Key == core.KeyArrowRight {
				if tt.cursorRow < 0 {
					tt.SetCellCursor(0, 0)
					return true
				}
				nr := tt.cursorRow
				nc := tt.cursorCol
				if ev.Key == core.KeyArrowLeft {
					nc--
				} else {
					nc++
				}
				if nc < 0 || nc >= len(tt.columns) {
					return true
				}
				tt.SetCellCursor(nr, nc)
				return true
			}
			if ev.Key == core.KeyHome {
				if tt.cursorRow >= 0 {
					tt.SetCellCursor(tt.cursorRow, 0)
				}
				return true
			}
			if ev.Key == core.KeyEnd {
				if tt.cursorRow >= 0 {
					tt.SetCellCursor(tt.cursorRow, len(tt.columns)-1)
				}
				return true
			}
			if tt.cursorRow < 0 {
				tt.SetCellCursor(0, 0)
				return true
			}
			nr := tt.cursorRow
			if ev.Key == core.KeyArrowUp {
				nr--
			} else {
				nr++
			}
			if nr < 0 || nr >= len(tt.visible) {
				return true
			}
			tt.SetCellCursor(nr, tt.cursorCol)
			return true
		case core.KeyC:
			if ev.Modifiers.Primary() {
				if cell := tt.cursorCell(); cell != nil {
					_ = clipboard.SetClipboard(quoteTSVField(cell.GridValue()))
				}
				return true
			}
			return false
		}
		return true
	}
	cell := tt.cursorCell()
	editing := cell != nil && cell.IsEditing()
	if editing && cell.GridKey(ev) {
		// A cell that takes keys while editing gets first refusal; the
		// keys it declines (Enter, Tab, Escape, the cursor arrows,
		// Ctrl+C and Ctrl+V) stay with the grid below.
		return true
	}
	switch ev.Key {
	case core.KeyArrowLeft:
		if editing {
			// The cell declined the key: moving the cursor or clearing
			// the cell mid-edit would fight the edit in progress.
			return true
		}
		tt.moveCursor(0, -1)
		return true
	case core.KeyArrowRight:
		if editing {
			return true
		}
		tt.moveCursor(0, +1)
		return true
	case core.KeyArrowUp:
		tt.moveCursor(-1, 0) // commits any open edit via SetCellCursor
		return true
	case core.KeyArrowDown:
		tt.moveCursor(+1, 0)
		return true
	case core.KeyEnter:
		if editing {
			cell.CommitEdit()
		}
		// Enter commits and steps down a row but never leaves the grid —
		// ArrowDown off the bottom edge handles exit, Tab handles
		// row-append. A commit shouldn't eject the caret from the table.
		if tt.cursorRow >= 0 && tt.cursorRow+1 < len(tt.visible) {
			tt.SetCellCursor(tt.cursorRow+1, tt.cursorCol)
		}
		return true
	case core.KeyTab:
		tt.moveCursorTab(ev.Modifiers.Has(core.ModShift))
		return true
	case core.KeyEscape:
		if editing {
			cell.CancelEdit()
			tt.Repaint()
			return true
		}
		return false // not editing — let Esc bubble (editor handoff)
	case core.KeyBackspace, core.KeyDelete:
		if editing {
			return true
		}
		tt.clearCursorCell()
		return true
	case core.KeyHome:
		if editing {
			return true
		}
		if tt.cursorRow >= 0 {
			tt.SetCellCursor(tt.cursorRow, 0)
		}
		return true
	case core.KeyEnd:
		if editing {
			return true
		}
		if tt.cursorRow >= 0 {
			tt.SetCellCursor(tt.cursorRow, len(tt.columns)-1)
		}
		return true
	case core.KeyC:
		if !ev.Modifiers.Primary() {
			return false
		}
		if cell := tt.cursorCell(); cell != nil {
			// Spreadsheet copy takes the underlying value: the raw edit
			// value when one is set, the display text otherwise. Quote it so
			// a value holding a newline or tab pastes back into one cell.
			_ = clipboard.SetClipboard(quoteTSVField(cell.GridValue()))
		}
		return true
	case core.KeyV:
		if !ev.Modifiers.Primary() {
			return false
		}
		if text, err := clipboard.GetClipboard(); err == nil && text != "" {
			tt.pasteFromClipboard(text)
		}
		return true
	}
	return false
}

// pasteFromClipboard writes TSV clipboard content into the grid starting at
// the cursor cell. parseTSV splits rows and columns and honors quoted fields
// holding newlines or tabs. Cells outside the grid bounds are silently
// skipped.
//
// An unset cursor aborts the whole paste. The per-cell bounds check below skips
// a negative index rather than cancelling, so pasting from (-1, -1) — the cursor
// a grid carries until something is clicked — used to SLIDE the block up and
// left by one and drop what fell off, landing a corner of the clipboard on row 0.
//
// Each write is announced through the same hooks a manual edit uses. Without
// them a paste into a data-bound table changed only the in-memory nodes: it
// looked applied, and was gone on the next reload.
func (tt *Tree) pasteFromClipboard(text string) {
	if tt.accessRead() {
		return
	}
	if tt.cursorRow < 0 || tt.cursorCol < 0 {
		return
	}
	rows := parseTSV(text)
	startRow, startCol := tt.cursorRow, tt.cursorCol
	wrote := false
	for dr, row := range rows {
		if len(row) == 0 {
			continue
		}
		for dc, cellText := range row {
			row, col := startRow+dr, startCol+dc
			if row >= len(tt.visible) || col >= len(tt.columns) {
				continue
			}
			node := tt.visible[row]
			writeCellText(node, col, cellText)
			wrote = true
			tt.publishCellEdited(node, col, cellText)
		}
	}
	if wrote {
		tt.announceRows(RowsUpdated, "", 0, nil)
	}
	tt.invalidateCellCache()
	tt.Repaint()
}

// gridHandleTextInput starts (or continues) editing the cursor cell with a
// typed rune. Wired as Tree.OnTextInput; a no-op unless GridEdit is set.
func (tt *Tree) gridHandleTextInput(r rune) {
	if !tt.GridEdit || tt.accessRead() || r < 0x20 {
		return
	}
	cell := tt.cursorCell()
	if cell == nil {
		return
	}
	if !cell.IsEditing() {
		// A cell that cannot edit declines by leaving IsEditing false,
		// and the rune is dropped — the same outcome a non-Editable
		// Label cell had before the seam.
		cell.BeginEdit()
	}
	if cell.IsEditing() {
		cell.GridTextInput(r)
	}
}
