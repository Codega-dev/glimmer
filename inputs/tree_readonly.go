package inputs

// SetReadOnly switches the Tree between a working table and a figure.
//
// On, it pins every control that edits or navigates off, takes out the carets
// that would collapse rows, and clears any selection: no label or cell edit, no
// add or delete, no sort, filter, column resize or reorder, no row drag, no
// selection and no keyboard cursor. A press on a row still reports through
// SubscribeRowClicked, so a host can follow a click on a task. The rows stay
// as expanded as they were; expand them first.
//
// Off lifts the gates and nothing more: the flags SetReadOnly cleared stay
// cleared, and the caller sets back the ones it wants.
func (tt *Tree) SetReadOnly(on bool) {
	if on == tt.ReadOnly {
		return
	}
	tt.ReadOnly = on
	if on {
		tt.Editable, tt.Deletable, tt.Insertable = false, false, false
		tt.ResizableColumns, tt.ReorderableColumns = false, false
		tt.ShowSort, tt.ShowFilter = false, false
		tt.RowReorder = RowReorderOff
		tt.SuppressCaret = true
		tt.Selection = SelectionNone
		tt.ClearSelection()
	}
	tt.invalidateCellCache()
	tt.staleColumnWidths()
	tt.Repaint()
}
