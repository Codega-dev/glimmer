package inputs

// NewTable returns a Tree pre-configured as a flat multi-column table
// (the TreeTable variant): hierarchy suppressed and root hidden, but the
// header strip kept. Add rows with AppendRow or by populating Root().Children.
//
// Table used to be its own type (struct{ *Tree }); it is now just this
// constructor over the consolidated Tree + TreeVariant. At AccessRead
// the table behaves as with Editable off.
func NewTable(id string) *Tree {
	t := NewTree(id)
	t.SetVariant(TreeTable)
	return t
}

// TableFromSlice builds a Table backed by a SliceSource[T] with cols as the
// column layout. Items are rendered through row(); the returned Row supplies
// the per-column Cells (or nil entries that fall through to CellFor). The
// source is reachable via tree.Source().(*SliceSource[T]) so the caller can wire
// Key / Kids / mutators after construction.
func TableFromSlice[T any](id string, items []T, cols []TreeColumn, row func(T) Row) *Tree {
	t := NewTable(id)
	src := &SliceSource[T]{Items: items, Cols: cols, Row: row}
	t.SetSource(src)
	return t
}
