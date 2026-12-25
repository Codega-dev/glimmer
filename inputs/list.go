package inputs

// NewList returns a Tree pre-configured as a flat single-column list
// (the TreeList variant): header strip suppressed, caret column + indent
// suppressed, root hidden. Use it for Material 3 list-item lists (context menus,
// dropdowns, places lists); use a plain Tree (TreeGrid) when you need
// hierarchy. Set CellFor (or SetCellFor) to render row content; SetDense
// switches to the compact 32dp row height.
//
// List used to be its own type (struct{ *Tree }); it is now just this
// constructor over the consolidated Tree + TreeVariant. At AccessRead
// the list behaves as with Editable off.
func NewList(id string) *Tree {
	l := NewTree(id)
	l.SetVariant(TreeList)
	return l
}

// ListFromSlice builds a single-column List backed by a SliceSource[T]. Items
// are rendered through row(), which returns a Row carrying the row's Label (and
// optionally Cells / Key). Mutating the source via the SliceSource accessors
// (Append / Update / Remove) refreshes the rendered rows through Changes().
//
// The returned Tree's source is reachable via tree.Source().(*SliceSource[T]).
// Supply a Key on the SliceSource after construction for keyed Update / Remove.
func ListFromSlice[T any](id string, items []T, row func(T) Row) *Tree {
	l := NewList(id)
	src := &SliceSource[T]{Items: items, Row: row}
	l.SetSource(src)
	return l
}
