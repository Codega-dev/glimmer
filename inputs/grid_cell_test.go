package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// fakeGridCell is a GridCellEditor test cell: it embeds *Label so it
// paints like a real cell widget, and defines all seven seam methods
// itself. It holds a value (the cell's text when built); BeginEdit
// remembers it, CancelEdit restores it, and it takes Enter and
// ArrowDown so a test can tell the cell's keys from the grid's.
type fakeGridCell struct {
	*Label
	value    string
	editing  bool
	remember string
}

func (f *fakeGridCell) BeginEdit() {
	f.editing = true
	f.remember = f.value
}

func (f *fakeGridCell) IsEditing() bool { return f.editing }

func (f *fakeGridCell) CommitEdit() { f.editing = false }

func (f *fakeGridCell) CancelEdit() {
	f.editing = false
	f.value = f.remember
}

func (f *fakeGridCell) GridKey(ev *core.KeyEvent) bool {
	switch ev.Key {
	case core.KeyEnter, core.KeyArrowDown:
		return true
	}
	return false
}

func (f *fakeGridCell) GridTextInput(r rune) {
	f.value += string(r)
}

func (f *fakeGridCell) GridValue() string { return f.value }

func installFakeClipboard(t *testing.T, text string) *fakeClipboard {
	t.Helper()
	c := &fakeClipboard{text: text}
	clipboard.SetClipboardAPI(c)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	return c
}

// fakeCellTree builds a grid-edit tree whose every cell is a fresh
// fakeGridCell holding the node's text.
func fakeCellTree(t *testing.T, rows [][2]string) *Tree {
	t.Helper()
	tt := gridEditTree(rows)
	tt.CellFor = func(node *TreeNode, col int) core.Widget {
		text := cellTextFor(node, col)
		return &fakeGridCell{Label: NewLabel("fake", text), value: text}
	}
	tt.invalidateCellCache()
	return tt
}

func TestGridCellEditorSeam(t *testing.T) {
	// Values hold no tab, newline or quote, so the clipboard carries
	// the GridValue verbatim.
	tt := fakeCellTree(t, [][2]string{{"a", "1"}, {"b", "2"}})

	tt.SetCellCursor(0, 0)
	tt.BeginCellEdit()
	cell, ok := tt.cellFor(tt.visible[0], 0).(*fakeGridCell)
	if !ok {
		t.Fatal("cell (0,0) is not a fakeGridCell")
	}
	if !cell.IsEditing() {
		t.Fatal("BeginCellEdit did not start editing the cursor cell")
	}

	// Enter is the cell's: it consumes the key, stays editing, and the
	// cursor does not step down.
	tt.handleKey(&core.KeyEvent{Key: core.KeyEnter})
	if !cell.IsEditing() {
		t.Error("Enter on a cell that takes it should leave the cell editing")
	}
	if r, c := tt.cursorRow, tt.cursorCol; r != 0 || c != 0 {
		t.Errorf("after Enter: cursor (%d,%d), want (0,0)", r, c)
	}

	clip := installFakeClipboard(t, "")
	tt.handleKey(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	if !cell.IsEditing() {
		t.Error("Ctrl+C should leave the cell editing")
	}
	if clip.text != cell.GridValue() {
		t.Errorf("clipboard = %q, want the cell's GridValue %q", clip.text, cell.GridValue())
	}

	cell.value = "changed"
	tt.handleKey(&core.KeyEvent{Key: core.KeyEscape})
	if cell.IsEditing() {
		t.Error("Escape should leave the cell not editing")
	}
	if cell.value != "a" {
		t.Errorf("after Escape: value = %q, want the remembered %q", cell.value, "a")
	}

	tt.BeginCellEdit()
	tt.handleKey(&core.KeyEvent{Key: core.KeyTab})
	if cell.IsEditing() {
		t.Error("Tab should leave the cell not editing")
	}
	if r, c := tt.cursorRow, tt.cursorCol; r != 0 || c != 1 {
		t.Errorf("after Tab: cursor (%d,%d), want (0,1)", r, c)
	}
}

func TestLabelGridCellKeys(t *testing.T) {
	lbl := NewLabel("l", "text")
	lbl.Editable = true
	lbl.BeginEdit()
	if !lbl.IsEditing() {
		t.Fatal("an Editable label should begin editing")
	}
	cell := labelGridCell{lbl}

	// The grid's keys are declined; the six caret/delete keys are the
	// cell's.
	for _, ev := range []*core.KeyEvent{
		{Key: core.KeyEnter},
		{Key: core.KeyTab},
		{Key: core.KeyEscape},
		{Key: core.KeyArrowUp},
		{Key: core.KeyArrowDown},
		{Key: core.KeyC, Modifiers: core.ModCtrl},
		{Key: core.KeyV, Modifiers: core.ModCtrl},
	} {
		if cell.GridKey(ev) {
			t.Errorf("GridKey(%v) = true, want false", ev.Key)
		}
	}
	for _, key := range []core.Key{
		core.KeyArrowLeft, core.KeyArrowRight, core.KeyBackspace,
		core.KeyDelete, core.KeyHome, core.KeyEnd,
	} {
		if !cell.GridKey(&core.KeyEvent{Key: key}) {
			t.Errorf("GridKey(%v) = false, want true", key)
		}
	}

	if got := cell.GridValue(); got != "text" {
		t.Errorf("GridValue = %q, want %q (the display text)", got, "text")
	}
	lbl.SetEditValue("raw")
	if got := cell.GridValue(); got != "raw" {
		t.Errorf("GridValue = %q, want %q (the edit value)", got, "raw")
	}
}

func TestBeginCellEditStartsEditing(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}})

	// The cursor is unset: there is no cell to edit.
	tt.BeginCellEdit()
	for r := range tt.visible {
		for c := range tt.columns {
			if lbl, ok := tt.cellFor(tt.visible[r], c).(*Label); ok && lbl.IsEditing() {
				t.Errorf("cell (%d,%d) editing with the cursor unset", r, c)
			}
		}
	}

	tt.SetCellCursor(0, 0)
	tt.BeginCellEdit()
	lbl, ok := tt.cellFor(tt.visible[0], 0).(*Label)
	if !ok {
		t.Fatal("cell (0,0) is not a *Label")
	}
	if !lbl.IsEditing() {
		t.Fatal("BeginCellEdit after SetCellCursor did not start editing")
	}
}

// Without GridEdit the Tree does not pass on what is typed, so the cell has the focus;
// with it the Tree keeps the focus, for its cursor.
func TestBeginCellEditFocus(t *testing.T) {
	defer dispatch.SetFocus(nil)
	for _, grid := range []bool{false, true} {
		tt := gridEditTree([][2]string{{"a", "1"}})
		tt.GridEdit = grid
		defer dispatch.SetActiveDispatcher(dispatch.SetActiveDispatcher(dispatch.NewDispatcher()))
		dispatch.SetFocus(tt)
		tt.SetCellCursor(0, 0)
		tt.BeginCellEdit()
		want := core.Widget(tt)
		if !grid {
			want = tt.cellFor(tt.visible[0], 0)
		}
		if got := dispatch.Focused(); got != want {
			t.Errorf("GridEdit %v: the focus is on %T", grid, got)
		}
		if !tt.cursorCell().IsEditing() {
			t.Errorf("GridEdit %v: nothing is being edited", grid)
		}
	}
}

func TestClearNonLabelCellRebuildsIt(t *testing.T) {
	tt := fakeCellTree(t, [][2]string{{"a", "1"}})
	tt.SetCellCursor(0, 1)

	before, ok := tt.cellFor(tt.visible[0], 1).(*fakeGridCell)
	if !ok {
		t.Fatal("cell (0,1) is not a fakeGridCell")
	}

	tt.handleKey(&core.KeyEvent{Key: core.KeyBackspace})
	if got := cellTextFor(tt.visible[0], 1); got != "" {
		t.Errorf("Texts[1] after Backspace = %q, want empty", got)
	}
	after, ok := tt.cellFor(tt.visible[0], 1).(*fakeGridCell)
	if !ok {
		t.Fatal("rebuilt cell (0,1) is not a fakeGridCell")
	}
	if after == before {
		t.Error("cell (0,1) was not rebuilt: same fakeGridCell")
	}
	if got := after.GridValue(); got != "" {
		t.Errorf("rebuilt value = %q, want empty", got)
	}
}

func TestGridSkipsLabelEmbedders(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}})
	tt.CellFor = func(node *TreeNode, col int) core.Widget {
		if col == 1 {
			return NewButton("btn", cellTextFor(node, col))
		}
		return NewLabel("lbl", node.Label)
	}
	tt.invalidateCellCache()
	tt.SetCellCursor(0, 1)

	// A Button cell takes no grid edit: the cursor cell stays nil.
	if cell := tt.cursorCell(); cell != nil {
		t.Errorf("cursorCell on a Button cell = %v, want nil", cell)
	}
	btn, ok := tt.cellFor(tt.visible[0], 1).(*Button)
	if !ok {
		t.Fatal("cell (0,1) is not a *Button")
	}

	tt.BeginCellEdit()
	tt.OnTextInput('X')
	for r := range tt.visible {
		for c := range tt.columns {
			if lbl, ok := tt.cellFor(tt.visible[r], c).(*Label); ok && lbl.IsEditing() {
				t.Errorf("cell (%d,%d) editing after BeginCellEdit + typing", r, c)
			}
		}
	}

	clip := installFakeClipboard(t, "before")
	tt.handleKey(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	if clip.text != "before" {
		t.Errorf("clipboard = %q, want %q (unchanged)", clip.text, "before")
	}

	tt.handleKey(&core.KeyEvent{Key: core.KeyBackspace})
	if got := cellTextFor(tt.visible[0], 1); got != "" {
		t.Errorf("Texts[1] after Backspace = %q, want empty", got)
	}
	if btn2, ok := tt.cellFor(tt.visible[0], 1).(*Button); !ok || btn2 != btn {
		t.Error("cell (0,1) was rebuilt; want the same *Button")
	}
}
