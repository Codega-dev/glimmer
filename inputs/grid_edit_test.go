package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// gridEditTree builds a 2-column flat Tree in grid-edit mode with the given
// (col0, col1) row pairs. GridEdit is set before Layout so the cached cells
// are built editable.
func gridEditTree(rows [][2]string) *Tree {
	tt := NewTree("ge")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Age", Sizing: ColumnFixed, Width: 120},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.GridEdit = true
	root := &TreeNode{Expanded: true}
	for _, r := range rows {
		root.Children = append(root.Children, &TreeNode{
			Label: r[0],
			Texts: []string{"", r[1]},
		})
	}
	// Tab-append and type-to-edit commit through
	// staticMutator (a sourced grid needs a host Mutator); the fixture
	// stays static so the write path keeps coverage.
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	return tt
}

func TestGridEdit_ArrowNavAndExit(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(0, 0)

	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowRight})
	if r, c := tt.cursorRow, tt.cursorCol; r != 0 || c != 1 {
		t.Fatalf("after Right: (%d,%d), want (0,1)", r, c)
	}
	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowDown})
	if r, c := tt.cursorRow, tt.cursorCol; r != 1 || c != 1 {
		t.Fatalf("after Down: (%d,%d), want (1,1)", r, c)
	}

	var exited GridEdge
	fired := false
	tt.SubscribeGridExit(func(e GridEdge) { exited, fired = e, true })
	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowDown})
	if !fired || exited != GridEdgeBottom {
		t.Errorf("Down off the last row: fired=%v edge=%d, want true/GridEdgeBottom", fired, exited)
	}
	if r, c := tt.cursorRow, tt.cursorCol; r != 1 || c != 1 {
		t.Errorf("cursor moved on exit: (%d,%d), want (1,1)", r, c)
	}
}

func TestGridEdit_TabAppendsRow(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(1, 1) // last cell
	rowsBefore := len(tt.visible)

	tt.handleKey(&core.KeyEvent{Key: core.KeyTab})
	if len(tt.visible) != rowsBefore+1 {
		t.Fatalf("Tab past last cell: rows = %d, want %d", len(tt.visible), rowsBefore+1)
	}
	if r, c := tt.cursorRow, tt.cursorCol; r != 2 || c != 0 {
		t.Errorf("after append: cursor (%d,%d), want (2,0)", r, c)
	}
}

func TestGridEdit_ShiftTabExitsTop(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(0, 0)
	var exited GridEdge
	fired := false
	tt.SubscribeGridExit(func(e GridEdge) { exited, fired = e, true })
	tt.handleKey(&core.KeyEvent{Key: core.KeyTab, Modifiers: core.ModShift})
	if !fired || exited != GridEdgeTop {
		t.Errorf("Shift+Tab off the first cell: fired=%v edge=%d, want true/GridEdgeTop", fired, exited)
	}
}

func TestGridEdit_TypeToEdit(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(0, 0)

	tt.gridHandleTextInput('X')
	if lbl := tt.cursorCell(); lbl == nil || !lbl.IsEditing() {
		t.Fatal("typing a printable rune should start editing the cursor cell")
	}
	tt.gridHandleTextInput('Y')
	tt.handleKey(&core.KeyEvent{Key: core.KeyEnter}) // commit

	if got := cellTextFor(tt.visible[0], 0); got != "XY" {
		t.Errorf("after type-to-edit + commit: cell = %q, want %q", got, "XY")
	}
	// Enter also moved the cursor down.
	if r, _ := tt.cursorRow, tt.cursorCol; r != 1 {
		t.Errorf("Enter should move the cursor down: row = %d, want 1", r)
	}
}

func TestGridEdit_BackspaceClearsCell(t *testing.T) {
	tt := gridEditTree([][2]string{{"hello", "1"}})
	tt.SetCellCursor(0, 0)
	tt.handleKey(&core.KeyEvent{Key: core.KeyBackspace})
	if got := cellTextFor(tt.visible[0], 0); got != "" {
		t.Errorf("Backspace on the cursor cell: %q, want empty", got)
	}
}

func TestGridEdit_HomeEndJumpColumns(t *testing.T) {
	tt := gridEditTree([][2]string{{"a", "1"}, {"b", "2"}})
	tt.SetCellCursor(0, 1)

	tt.handleKey(&core.KeyEvent{Key: core.KeyHome})
	if r, c := tt.cursorRow, tt.cursorCol; r != 0 || c != 0 {
		t.Errorf("Home: cursor (%d,%d), want (0,0) — first column", r, c)
	}
	tt.handleKey(&core.KeyEvent{Key: core.KeyEnd})
	if r, c := tt.cursorRow, tt.cursorCol; r != 0 || c != 1 {
		t.Errorf("End: cursor (%d,%d), want (0,1) — last column", r, c)
	}
}

// TestGridEdit_OffByDefault confirms a plain Tree still does row-selection
// navigation — grid-edit must not change non-grid trees.
func TestGridEdit_OffByDefault(t *testing.T) {
	tt := gridTree([][2]string{{"a", "1"}, {"b", "2"}})
	if tt.GridEdit {
		t.Fatal("GridEdit should default to false")
	}
	tt.handleKey(&core.KeyEvent{Key: core.KeyArrowDown})
	if tt.firstSelected() != 0 {
		t.Errorf("plain Tree ArrowDown should select row 0, got %d", tt.firstSelected())
	}
}

func newGridTestClipboard(t *testing.T, text string) *fakeClipboard {
	t.Helper()
	c := &fakeClipboard{text: text}
	installClipboard(t, c)
	return c
}

func TestGridCopyQuotesMultiLineValue(t *testing.T) {
	tt := gridEditTree([][2]string{{"a\nb", "1"}})
	tt.SetCellCursor(0, 0)
	c := newGridTestClipboard(t, "")
	tt.handleKey(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	if want := "\"a\nb\""; c.text != want {
		t.Errorf("copy of multiline cell = %q, want %q", c.text, want)
	}
}

func TestGridCopyDoublesQuotes(t *testing.T) {
	tt := gridEditTree([][2]string{{`say "hi"`, "1"}})
	tt.SetCellCursor(0, 0)
	c := newGridTestClipboard(t, "")
	tt.handleKey(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})
	if want := `"say ""hi"""`; c.text != want {
		t.Errorf("copy of quoted cell = %q, want %q", c.text, want)
	}
}

func TestGridPasteQuotedFieldFillsOneCell(t *testing.T) {
	tt := gridEditTree([][2]string{{"", ""}})
	tt.SetCellCursor(0, 0)
	newGridTestClipboard(t, "\"a\nb\"\tc")
	tt.handleKey(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	if got := cellTextFor(tt.visible[0], 0); got != "a\nb" {
		t.Errorf("cell (0,0) = %q, want %q", got, "a\nb")
	}
	if got := cellTextFor(tt.visible[0], 1); got != "c" {
		t.Errorf("cell (0,1) = %q, want %q", got, "c")
	}
}

func TestGridPasteUnquotedNewlineMakesTwoRows(t *testing.T) {
	tt := gridEditTree([][2]string{{"", ""}, {"", ""}})
	tt.SetCellCursor(0, 0)
	newGridTestClipboard(t, "a\nb")
	tt.handleKey(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	if got := cellTextFor(tt.visible[0], 0); got != "a" {
		t.Errorf("cell (0,0) = %q, want %q", got, "a")
	}
	if got := cellTextFor(tt.visible[1], 0); got != "b" {
		t.Errorf("cell (1,0) = %q, want %q", got, "b")
	}
}

func TestGridPasteQuotedBlock(t *testing.T) {
	values, block := tsvRoundTripFixture()
	tt := gridEditTree([][2]string{{"x0", "y0"}, {"x1", "y1"}})
	tt.SetCellCursor(0, 0)
	newGridTestClipboard(t, block)
	tt.handleKey(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
	for r := range values {
		for c := range values[r] {
			if got := cellTextFor(tt.visible[r], c); got != values[r][c] {
				t.Errorf("cell (%d,%d) = %q, want %q", r, c, got, values[r][c])
			}
		}
	}
}
