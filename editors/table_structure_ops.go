package editors

// The table embed's structural operations: inserting and deleting rows and
// columns anywhere in the grid, and removing the whole table. Every one of
// them lands as a single undo step; the table-structure menu (and Shift+F10)
// calls them by name. In every method row is a body row index as the Tree's
// cell cursor counts, or -1 for the header row, and col is a column index —
// together the cell the user acted on.

// commitPendingCellEdit commits an in-progress cell edit before a structural
// change, so the edit and the structure change stay separately undoable —
// the same split cell commits have always had.
func (r *tableEmbedRenderer) commitPendingCellEdit() {
	if row, col := r.table.CellCursor(); row >= 0 && col >= 0 {
		r.table.SetCellCursor(row, col)
	}
}

// applyStructure installs next as the grid and makes the change one undo
// step: rebuildFromAttrs runs with syncing set and records the new grid in
// committed, so the rows-changed hook adds no second op, and the single
// OnCommit call becomes one OpSetAttr on the doc. syncEmbedRenderers then
// finds the attr already matching and does not rebuild again. The cell
// cursor lands on (row, col); a grid left without body rows leaves it unset.
func (r *tableEmbedRenderer) applyStructure(next gridSnapshot, row, col int) {
	grid := encodeGrid(next)
	r.rebuildFromAttrs(grid)
	if r.OnCommit != nil {
		r.OnCommit(grid)
	}
	if len(next.rows) == 0 {
		return
	}
	r.table.SetCellCursor(row, col)
}

// insertRow adds an empty body row: below the acted-on row (body index 0
// when the action came from the header) when below, otherwise over it.
// Above the header does nothing — a GFM table must keep its header. The
// cursor lands on the new row, same column.
func (r *tableEmbedRenderer) insertRow(row, col int, below bool) {
	at := row
	if row == -1 {
		if !below {
			return
		}
		at = 0
	} else if below {
		at = row + 1
	}
	r.commitPendingCellEdit()
	r.applyStructure(gridInsertRow(r.snapshot(), at), at, col)
}

// deleteRow removes the acted-on body row; row == -1 promotes the first
// body row to the header instead — a GFM table needs one. When the delete
// would leave the grid with no way to form a table, the whole table goes.
// The cursor lands on min(row, R-1) — or row 0 after the header is
// deleted — same column.
func (r *tableEmbedRenderer) deleteRow(row, col int) {
	r.commitPendingCellEdit()
	next, ok := gridDeleteRow(r.snapshot(), row)
	if !ok {
		r.deleteTable()
		return
	}
	cursorRow := 0
	if row >= 0 && len(next.rows) > 0 {
		cursorRow = row
		if cursorRow > len(next.rows)-1 {
			cursorRow = len(next.rows) - 1
		}
	}
	r.applyStructure(next, cursorRow, col)
}

// insertColumn adds a column at col when the action came from the cell's
// left side, otherwise at col+1. The new column takes the auto alignment,
// so each existing column's alignment moves with its cells. The cursor
// lands on the new column, same row (row 0 when the action came from the
// header).
func (r *tableEmbedRenderer) insertColumn(row, col int, right bool) {
	at := col
	if right {
		at = col + 1
	}
	r.commitPendingCellEdit()
	cursorRow := row
	if cursorRow < 0 {
		cursorRow = 0
	}
	r.applyStructure(gridInsertColumn(r.snapshot(), at), cursorRow, at)
}

// deleteColumn removes the acted-on column; a one-column grid reports the
// grid unformable and the whole table goes instead. The cursor lands on
// min(col, C-1) — or row 0 when the action came from the header.
func (r *tableEmbedRenderer) deleteColumn(row, col int) {
	r.commitPendingCellEdit()
	next, ok := gridDeleteColumn(r.snapshot(), col)
	if !ok {
		r.deleteTable()
		return
	}
	cursorRow := row
	if cursorRow < 0 {
		cursorRow = 0
	}
	cursorCol := col
	if cursorCol > len(next.headers)-1 {
		cursorCol = len(next.headers) - 1
	}
	r.applyStructure(next, cursorRow, cursorCol)
}

// deleteTable removes the whole table through the host's onRemove, which
// runs it as one undo step. Nothing happens when the host wired none.
func (r *tableEmbedRenderer) deleteTable() {
	if r.onRemove != nil {
		r.onRemove()
	}
}

// removeTableEmbed deletes the paragraph holding embedID's table from the
// document as one undo step, so the whole removal reverts with one Ctrl+Z.
// The caret lands in the block that followed the table's paragraph when one
// exists, otherwise in the one before it, otherwise in a fresh empty
// paragraph where the table was — a document must always leave somewhere
// to type. Keyboard focus returns to the editor, which owns the caret now.
func (e *Editor) removeTableEmbed(embedID string) {
	if !e.Editable() {
		return
	}
	block := BlockOf(e.Doc, embedID)
	if block == nil || block == e.Doc {
		return
	}
	parent, idx := FindParent(e.Doc, block.NodeID())
	if parent == nil {
		return
	}
	siblings := parent.Children()
	var nextNode, prevNode Node
	if idx+1 < len(siblings) {
		nextNode = siblings[idx+1]
	}
	if idx > 0 {
		prevNode = siblings[idx-1]
	}
	e.beginUndoGroup()
	_ = e.applyOp(&OpRemoveNode{
		NodeID:   block.NodeID(),
		AuthorID: e.Author,
		Stamp:    nextLamportTS(),
	})
	switch {
	case nextNode != nil:
		e.moveAndCollapse(FirstPosition(nextNode))
	case prevNode != nil:
		e.moveAndCollapse(LastPosition(prevNode))
	default:
		para := NewParagraphNode()
		para.AppendChild(NewTextRunNode(""))
		_ = e.applyOp(&OpInsertNode{
			ParentID: parent.NodeID(),
			Index:    idx,
			Inserted: para,
			AuthorID: e.Author,
			Stamp:    nextLamportTS(),
		})
		e.moveAndCollapse(FirstPosition(para))
	}
	e.endUndoGroup()
	e.AcceptFocus()
}
