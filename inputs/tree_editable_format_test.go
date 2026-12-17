package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// The raw values below exercise every formatted kind: a timestamp with an
// offset (no CellType, so the Auto form applies), a float under a "number"
// column, and a plain string that formatting leaves alone.
const (
	editableFmtRawTime = "2026-10-27T11:18:03.987023-04:00"
	editableFmtWant    = "Oct 27, 10:18 AM"
	editableFmtRawNum  = "42.0"
	editableFmtNum     = "42"
)

// editableFormatTree builds a static tree with a time, a number and a plain
// column in the requested mode ("editable", "gridedit" or "designer").
// The clock is fixed before any cell builds, so Auto forms are stable.
func editableFormatTree(t *testing.T, mode string) (*Tree, *TreeNode) {
	t.Helper()
	tt := NewTree("editablefmt-" + mode)
	fixTreeNow(t, treeTimeNow())
	tt.HideRoot = true
	cols := []TreeColumn{
		{Title: "Name"},
		{Title: "createdAt"},
		{Title: "Qty", CellType: "number"},
		{Title: "Note"},
	}
	switch mode {
	case "editable":
		// Each edited column declares its Editor (free text here — the
		// test is about formatting, not number validation).
		for i := range cols {
			cols[i].Editor = CellEditor{Kind: EditText}
		}
	case "gridedit":
		tt.GridEdit = true
	case "designer":
		tt.Designer.InDesigner = true
	default:
		t.Fatalf("unknown mode %q", mode)
	}
	tt.SetColumns(cols)
	row := &TreeNode{Label: "a", Texts: []string{"", editableFmtRawTime, editableFmtRawNum, "hello"}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{row}})
	tt.Refresh()
	return tt, row
}

// An Editable tree shows the Auto form for a timestamp column with no
// CellType, while the label's edit value carries the raw ISO string.
func TestTree_EditableFormatsTimeCellWithRawEditValue(t *testing.T) {
	for _, mode := range []string{"editable", "gridedit"} {
		tt, row := editableFormatTree(t, mode)
		rows := tt.VisibleNodes()
		if len(rows) != 1 {
			t.Fatalf("%s: visible rows = %d; want 1", mode, len(rows))
		}
		lbl, ok := tt.cellFor(rows[0], 1).(*Label)
		if !ok {
			t.Fatalf("%s: time cell type = %T; want *Label", mode, tt.cellFor(rows[0], 1))
		}
		if lbl.Text != editableFmtWant {
			t.Errorf("%s: time cell = %q; want Auto form %q", mode, lbl.Text, editableFmtWant)
		}
		if !lbl.HasEditValue() || lbl.EditValue() != editableFmtRawTime {
			t.Errorf("%s: edit value = %q (set=%v); want raw %q", mode, lbl.EditValue(), lbl.HasEditValue(), editableFmtRawTime)
		}
		_ = row
	}
}

// Double-clicking an editable time cell edits the raw string, and an
// unchanged commit sends the raw string to the mutator — never the
// display form.
func TestTree_EditableCommitUnchangedSendsRaw(t *testing.T) {
	tt, _ := editableFormatTree(t, "editable")
	rows := tt.VisibleNodes()
	lbl := tt.cellFor(rows[0], 1).(*Label)

	// Double-click opens the editor on the raw string.
	lbl.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !lbl.IsEditing() {
		t.Fatalf("double-click did not begin editing")
	}
	if got := string(lbl.editBuf); got != editableFmtRawTime {
		t.Fatalf("editBuf = %q; want raw %q", got, editableFmtRawTime)
	}

	var published string
	hits := 0
	tt.SubscribeDesignerCellEdited(func(ev DesignerCellEditedEvent) { published, hits = ev.Text, hits+1 })

	lbl.CommitEdit() // unchanged
	if hits != 1 || published != editableFmtRawTime {
		t.Errorf("mutator got %d commits with %q; want 1 with raw %q", hits, published, editableFmtRawTime)
	}
	if lbl.Text != editableFmtWant {
		t.Errorf("after commit: display = %q; want formatted %q", lbl.Text, editableFmtWant)
	}
	if !lbl.HasEditValue() || lbl.EditValue() != editableFmtRawTime {
		t.Errorf("after commit: edit value = %q; want raw %q", lbl.EditValue(), editableFmtRawTime)
	}
}

// Committing a new timestamp shows its formatted form with the edit value
// updated to the new raw string.
func TestTree_EditableCommitNewTimeReformats(t *testing.T) {
	tt, row := editableFormatTree(t, "editable")
	rows := tt.VisibleNodes()
	lbl := tt.cellFor(rows[0], 1).(*Label)

	const newRaw = "2026-11-13T15:04:05-05:00"
	lbl.BeginEdit() // select-all: typing replaces the raw buffer
	for _, r := range newRaw {
		lbl.OnTextInput(r)
	}
	lbl.CommitEdit()

	if got := row.Texts[1]; got != newRaw {
		t.Errorf("node.Texts[1] = %q; want committed %q", got, newRaw)
	}
	if lbl.Text != "Nov 13, 3:04 PM" {
		t.Errorf("after commit: display = %q; want %q", lbl.Text, "Nov 13, 3:04 PM")
	}
	if !lbl.HasEditValue() || lbl.EditValue() != newRaw {
		t.Errorf("after commit: edit value = %q; want new raw %q", lbl.EditValue(), newRaw)
	}
}

// A "number" column shows the formatted number but edits the raw one; a
// commit that converges onto the display clears the seam.
func TestTree_EditableNumberCellFormatsButEditsRaw(t *testing.T) {
	tt, row := editableFormatTree(t, "editable")
	rows := tt.VisibleNodes()
	lbl := tt.cellFor(rows[0], 2).(*Label)

	if lbl.Text != editableFmtNum {
		t.Errorf("number cell = %q; want formatted %q", lbl.Text, editableFmtNum)
	}
	if !lbl.HasEditValue() || lbl.EditValue() != editableFmtRawNum {
		t.Errorf("number edit value = %q; want raw %q", lbl.EditValue(), editableFmtRawNum)
	}

	lbl.BeginEdit()
	if got := string(lbl.editBuf); got != editableFmtRawNum {
		t.Fatalf("number editBuf = %q; want raw %q", got, editableFmtRawNum)
	}
	var published string
	tt.SubscribeDesignerCellEdited(func(ev DesignerCellEditedEvent) { published = ev.Text })
	lbl.CommitEdit() // unchanged
	if published != editableFmtRawNum {
		t.Errorf("mutator got %q; want raw %q", published, editableFmtRawNum)
	}

	// Committing "43" converges: display and value agree, seam cleared.
	lbl.BeginEdit()
	for _, r := range "43" {
		lbl.OnTextInput(r)
	}
	lbl.CommitEdit()
	if lbl.Text != "43" {
		t.Errorf("after converging commit: display = %q; want %q", lbl.Text, "43")
	}
	if lbl.HasEditValue() {
		t.Errorf("after converging commit: edit value still set to %q; want cleared", lbl.EditValue())
	}
	if got := row.Texts[2]; got != "43" {
		t.Errorf("node.Texts[2] = %q; want %q", got, "43")
	}
}

// GridEdit goes through the same seam: cursor-driven edits start from the
// raw value, Ctrl+C copies the raw value, and clearing drops both.
func TestTree_GridEditRawValueSeam(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	tt, row := editableFormatTree(t, "gridedit")
	rows := tt.VisibleNodes()
	if len(rows) != 1 {
		t.Fatalf("visible rows = %d; want 1", len(rows))
	}

	// Cursor-driven edit (the double-click path) starts from the raw string.
	tt.SetCellCursor(0, 1)
	tt.beginCursorEdit()
	lbl, _ := tt.cursorCell().(labelGridCell)
	if lbl.Label == nil || !lbl.Label.IsEditing() {
		t.Fatalf("beginCursorEdit did not start editing")
	}
	if got := string(lbl.Label.editBuf); got != editableFmtRawTime {
		t.Fatalf("grid editBuf = %q; want raw %q", got, editableFmtRawTime)
	}
	lbl.Label.CancelEdit()

	// Ctrl+C copies the underlying value, not the display.
	tt.gridHandleKey(gridKey(core.KeyC, core.ModCtrl))
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard: %v", err)
	}
	if got != editableFmtRawTime {
		t.Errorf("Ctrl+C copied %q; want raw %q", got, editableFmtRawTime)
	}

	// Type-to-edit still replaces the value as before.
	tt.gridHandleTextInput('2')
	tt.gridHandleTextInput('0')
	tt.handleKey(&core.KeyEvent{Key: core.KeyEnter}) // commit
	if got := row.Texts[1]; got != "20" {
		t.Errorf("after type-to-edit + commit: cell = %q; want %q", got, "20")
	}

	// Clearing the cell drops the display and the raw edit value.
	tt.SetCellCursor(0, 1)
	tt.handleKey(&core.KeyEvent{Key: core.KeyDelete})
	if got := row.Texts[1]; got != "" {
		t.Errorf("after Delete: cell = %q; want empty", got)
	}
	cell := tt.cursorCell()
	if cell == nil {
		t.Fatalf("cursor cell missing after clear")
	}
	lbl, ok := cell.(labelGridCell)
	if !ok {
		t.Fatalf("cursor cell after clear is %T; want a Label cell", cell)
	}
	if lbl.Label.Text != "" {
		t.Errorf("after Delete: label display = %q; want empty", lbl.Label.Text)
	}
	if lbl.Label.HasEditValue() {
		t.Errorf("after Delete: edit value still %q; want cleared", lbl.Label.EditValue())
	}
}

// An InDesigner tree still shows raw text: authors edit the real value,
// so there is no display/edit split.
func TestTree_DesignerStaysRaw(t *testing.T) {
	tt, _ := editableFormatTree(t, "designer")
	rows := tt.VisibleNodes()
	for col, want := range map[int]string{1: editableFmtRawTime, 2: editableFmtRawNum, 3: "hello"} {
		lbl, ok := tt.cellFor(rows[0], col).(*Label)
		if !ok {
			t.Fatalf("designer col %d: cell type = %T; want *Label", col, tt.cellFor(rows[0], col))
		}
		if lbl.Text != want {
			t.Errorf("designer col %d = %q; want raw %q", col, lbl.Text, want)
		}
		if lbl.HasEditValue() {
			t.Errorf("designer col %d has edit value %q; want none", col, lbl.EditValue())
		}
	}
}

// A value that is not a time, number or boolean carries no edit value:
// the display IS the value.
func TestTree_PlainCellHasNoEditValue(t *testing.T) {
	for _, mode := range []string{"editable", "gridedit"} {
		tt, _ := editableFormatTree(t, mode)
		rows := tt.VisibleNodes()
		lbl, ok := tt.cellFor(rows[0], 3).(*Label)
		if !ok {
			t.Fatalf("%s: plain cell type = %T; want *Label", mode, tt.cellFor(rows[0], 3))
		}
		if lbl.Text != "hello" {
			t.Errorf("%s: plain cell = %q; want %q", mode, lbl.Text, "hello")
		}
		if lbl.HasEditValue() {
			t.Errorf("%s: plain cell has edit value %q; want none", mode, lbl.EditValue())
		}
	}
}
