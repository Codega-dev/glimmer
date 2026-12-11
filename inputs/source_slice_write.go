package inputs

// rowWriter returns the RowMutator that writes this source's items, or nil
// when the source is read-only (no SetField or no Key).
func (s *SliceSource[T]) rowWriter(tt *Tree) RowMutator {
	if s.SetField == nil || s.Key == nil {
		return nil
	}
	return sliceWriter[T]{s: s, tt: tt}
}

// sliceWriter is the RowMutator and FieldUpdater of a writable SliceSource.
// Nested items (Kids) are out of scope, like the source's other mutators.
//
// **invariant:** an edit publishes exactly one ChangeUpdate for the row; a
// SetField error leaves the item unchanged and republishes it so the cell
// shows the stored value again.
type sliceWriter[T any] struct {
	s  *SliceSource[T]
	tt *Tree
}

// UpdateField copies the row's item, applies SetField to the copy and, on
// success, replaces the item through Update (Row rebuilt, so derived cells
// follow). On error the old item is republished unchanged.
func (w sliceWriter[T]) UpdateField(node *TreeNode, field, text string) {
	key := w.tt.RowKeyOf(node)
	for _, item := range w.s.Items {
		if w.s.Key(item) != key {
			continue
		}
		cp := item
		if err := w.s.SetField(&cp, field, text); err != nil {
			w.s.Update(key, item)
			return
		}
		w.s.Update(key, cp)
		return
	}
}

// UpdateCell writes by the column's Field; a column without one is a no-op.
func (w sliceWriter[T]) UpdateCell(node *TreeNode, col int, text string) {
	if col < 0 || col >= len(w.tt.columns) {
		return
	}
	if f := w.tt.columns[col].Field; f != "" {
		w.UpdateField(node, f, text)
	}
}

// DeleteRow removes the row's item.
func (w sliceWriter[T]) DeleteRow(node *TreeNode) {
	w.s.Remove(w.tt.RowKeyOf(node))
}

// InsertRow refuses: a slice cannot invent a stable key for a new item. A
// host that inserts sets Tree.Mutator.
func (w sliceWriter[T]) InsertRow(cells []string, done func(ok bool)) {
	if done != nil {
		done(false)
	}
}
