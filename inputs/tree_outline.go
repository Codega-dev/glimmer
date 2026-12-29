package inputs

// The events of a Tree whose rows a person arranges, by the names a page uses. They were
// first made for a designer's outline and named after it; both names are the same event.
type (
	// DesignerRowMovedEvent is RowMovedEvent under its first name.
	DesignerRowMovedEvent = RowMovedEvent
	// DesignerCellEditedEvent is CellEditedEvent under its first name.
	DesignerCellEditedEvent = CellEditedEvent
	// DesignerRowMenuEvent is RowMenuEvent under its first name.
	DesignerRowMenuEvent = RowMenuEvent
)

// SubscribeRowMoved registers fn for a row that was dragged to another place. Returns a
// handle that unsubscribes fn when called.
func (tt *Tree) SubscribeRowMoved(fn func(RowMovedEvent)) func() {
	return tt.SubscribeDesignerRowMoved(fn)
}

// SubscribeCellEdited registers fn for the text of a default cell that was edited. Returns
// a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeCellEdited(fn func(CellEditedEvent)) func() {
	return tt.SubscribeDesignerCellEdited(fn)
}

// SubscribeRowMenu registers fn for a right-click on a row. Returns a handle that
// unsubscribes fn when called.
func (tt *Tree) SubscribeRowMenu(fn func(RowMenuEvent)) func() {
	return tt.SubscribeDesignerRowMenu(fn)
}
