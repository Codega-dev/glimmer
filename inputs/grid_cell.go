package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// GridCellEditor is the seam through which a grid cell that is not a
// *Label edits itself while the Tree's cell cursor is on it: the grid
// offers keys and typed runes to the cell, and a cell that declines a
// key leaves it to the grid.
//
// **invariant:** CommitEdit and CancelEdit leave IsEditing false.
// **invariant:** the grid calls GridKey and GridTextInput only while
// IsEditing is true.
type GridCellEditor interface {
	// BeginEdit starts editing the cell (double-click, or the first
	// typed rune). A cell that cannot edit declines by leaving
	// IsEditing false.
	BeginEdit()
	// IsEditing reports whether the cell is currently in edit mode.
	IsEditing() bool
	// CommitEdit commits the open edit.
	CommitEdit()
	// CancelEdit discards the open edit.
	CancelEdit()
	// GridKey offers a key event to the cell while it is editing;
	// true means the cell consumed the key.
	GridKey(ev *core.KeyEvent) bool
	// GridTextInput offers a typed rune to the cell while it is
	// editing.
	GridTextInput(r rune)
	// GridValue returns the cell's current value — the value grid
	// copy writes to the clipboard.
	GridValue() string
}

// labelGridCell adapts a *Label to GridCellEditor so the grid edits its
// default Label cells through the same seam a custom cell uses.
//
// It is an adapter rather than methods on *Label because Button, Link
// and Chat embed *Label: methods promoted to those embedders would make
// their cells grid-editable too, and a control cell is not an editable
// text cell.
type labelGridCell struct{ *Label }

func (c labelGridCell) BeginEdit()      { c.Label.BeginEdit() }
func (c labelGridCell) IsEditing() bool { return c.Label.IsEditing() }
func (c labelGridCell) CommitEdit()     { c.Label.CommitEdit() }
func (c labelGridCell) CancelEdit()     { c.Label.CancelEdit() }

// GridKey forwards exactly the six keys the grid used to hand to a
// Label mid-edit (caret movement and deletion within the cell); every
// other key — the grid's own Enter, Tab, Escape, cursor arrows, Ctrl+C
// and Ctrl+V — is declined and stays with the grid.
func (c labelGridCell) GridKey(ev *core.KeyEvent) bool { return LabelGridKey(c.Label, ev) }

// LabelGridKey is GridCellEditor.GridKey for a cell that edits in l.
func LabelGridKey(l *Label, ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyArrowLeft, core.KeyArrowRight, core.KeyBackspace, core.KeyDelete, core.KeyHome, core.KeyEnd:
		if l.OnKeyDown != nil {
			l.OnKeyDown(ev)
		}
		return true
	}
	return false
}

func (c labelGridCell) GridTextInput(r rune) {
	if c.Label.OnTextInput != nil {
		c.Label.OnTextInput(r)
	}
}

// GridValue is the value grid copy writes: the raw edit value when one
// is set, the display text otherwise.
func (c labelGridCell) GridValue() string {
	if c.Label.HasEditValue() {
		return c.Label.EditValue()
	}
	return c.Label.Text
}
