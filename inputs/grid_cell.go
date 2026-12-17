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
