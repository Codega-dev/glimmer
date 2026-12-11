package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func keyEnd() *core.KeyEvent { return &core.KeyEvent{Key: core.KeyEnd} }

// TestTree_DefaultColumnOnConstruction ensures NewTree ships a single
// "Column 1" column out of the box so a freshly-dropped Tree on the
// designer canvas is immediately usable (instead of rendering as a
// chrome-only frame with no header strip).
func TestTree_DefaultColumnOnConstruction(t *testing.T) {
	tt := NewTree("tt")
	if got := len(tt.Columns()); got != 1 {
		t.Fatalf("NewTree Columns len = %d, want 1", got)
	}
	if got := tt.Columns()[0].Title; got != "Column 1" {
		t.Errorf("NewTree Columns[0].Title = %q, want %q", got, "Column 1")
	}
}

// TestTable_DefaultColumnInheritsFromTree confirms the Table variant
// keeps NewTree's default column — Table is meant to read as a populated
// data grid on drop, not an empty frame.
func TestTable_DefaultColumnInheritsFromTree(t *testing.T) {
	tb := NewTable("tb")
	if got := len(tb.Columns()); got != 1 {
		t.Fatalf("NewTable Columns len = %d, want 1", got)
	}
	if got := tb.Columns()[0].Title; got != "Column 1" {
		t.Errorf("NewTable Columns[0].Title = %q, want %q", got, "Column 1")
	}
}

// TestTree_DefaultCellRendersNodeLabel covers the cellFor fallback: with
// no node.Cells[col] and no Tree.CellFor set, cellFor builds a default
// Label whose text comes from node.Label for col 0 (so a row with
// Label="Row 1" is visible on screen).
func TestTree_DefaultCellRendersNodeLabel(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "C"}})
	ttKids := map[RowKey][]Row{"root": []Row{
		{Key: "Row 1", Label: "Row 1"},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	tt.Refresh()
	expandKey(t, tt, "root")

	row := tt.visible[1] // visible[0] is root; visible[1] is "Row 1"
	cell := tt.cellFor(row, 0)
	if cell == nil {
		t.Fatalf("cellFor(col 0) returned nil; want default Label")
	}
	lbl, ok := cell.(*Label)
	if !ok {
		t.Fatalf("default cell type = %T, want *Label", cell)
	}
	if got := lbl.Text; got != "Row 1" {
		t.Errorf("default cell text = %q, want %q (from node.Label)", got, "Row 1")
	}
}

// TestTree_DefaultCellUsesTextsForOtherColumns ensures the default cell
// for cols > 0 reads from node.Texts[col]. Col 0 keeps using node.Label
// so callers don't have to populate Texts to see a row label.
func TestTree_DefaultCellUsesTextsForOtherColumns(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}, {Title: "C"}})
	ttKids := map[RowKey][]Row{"root": []Row{
		{Key: "Row 1", Label: "Row 1", Texts: []string{"", "foo", "bar"}},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	tt.Refresh()
	expandKey(t, tt, "root")

	row := tt.visible[1]
	tests := []struct {
		col      int
		wantText string
	}{
		{0, "Row 1"}, // sources from Label, not Texts[0]
		{1, "foo"},
		{2, "bar"},
	}
	for _, tc := range tests {
		cell := tt.cellFor(row, tc.col)
		lbl, ok := cell.(*Label)
		if !ok {
			t.Fatalf("col %d: cell type = %T, want *Label", tc.col, cell)
		}
		if lbl.Text != tc.wantText {
			t.Errorf("col %d text = %q, want %q", tc.col, lbl.Text, tc.wantText)
		}
	}
}

// TestTree_DefaultCellEditableOnlyInDesigner verifies the editable
// affordance is gated by TreeDesignerHooks.InDesigner. Outside the
// designer the cell is a plain label (no double-click to edit); inside
// it's editable so garnish-style in-place authoring works.
func TestTree_DefaultCellEditableOnlyInDesigner(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "C"}})
	ttKids := map[RowKey][]Row{"root": []Row{
		{Key: "Row", Label: "Row"},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	tt.Refresh()
	expandKey(t, tt, "root")

	cell := tt.cellFor(tt.visible[1], 0).(*Label)
	if cell.Editable {
		t.Errorf("default cell Editable=true outside designer; want false")
	}

	// Reset and re-render in designer mode.
	tt.invalidateCellCache()
	tt.Designer.InDesigner = true
	cell = tt.cellFor(tt.visible[1], 0).(*Label)
	if !cell.Editable {
		t.Errorf("default cell Editable=false in designer mode; want true")
	}
}

// TestTree_DefaultCellCommitWritesBackToNode covers the commit path:
// editing a col-0 default cell updates node.Label, and editing a col-N
// cell updates node.Texts[N]. The designer's OnCellEdited callback
// fires with the new value so consumers can sync persistence.
func TestTree_DefaultCellCommitWritesBackToNode(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt.Designer.InDesigner = true
	var got struct {
		node *TreeNode
		col  int
		text string
		hits int
	}
	tt.SubscribeDesignerCellEdited(func(ev DesignerCellEditedEvent) {
		got.node, got.col, got.text = ev.Node, ev.Col, ev.Text
		got.hits++
	})
	row := &TreeNode{Label: "Old"}
	// commit write-back (node.Label/Texts mutated in
	// place + OnCellEdited) is staticMutator's contract; a sourced tree with
	// no host Mutator no-ops the commit by design. Pins the static path.
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{row}})
	tt.Refresh()

	// Col 0 commit → node.Label updated, hook fires with col=0.
	cell0 := tt.cellFor(row, 0).(*Label)
	cell0.BeginEdit()
	cell0.OnKeyDown(keyEnd()) // collapse selectAll so subsequent input appends
	for _, r := range "New" {
		cell0.OnTextInput(r)
	}
	cell0.CommitEdit()
	if row.Label != "OldNew" {
		t.Errorf("after col-0 commit: node.Label = %q, want %q", row.Label, "OldNew")
	}
	if got.hits != 1 || got.col != 0 || got.text != "OldNew" {
		t.Errorf("OnCellEdited(col 0): hits=%d col=%d text=%q; want 1, 0, OldNew", got.hits, got.col, got.text)
	}

	// Col 1 commit → node.Texts grown to length 2, Texts[1] updated,
	// hook fires with col=1.
	cell1 := tt.cellFor(row, 1).(*Label)
	cell1.BeginEdit()
	cell1.OnKeyDown(keyEnd())
	for _, r := range "Cell" {
		cell1.OnTextInput(r)
	}
	cell1.CommitEdit()
	if len(row.Texts) < 2 || row.Texts[1] != "Cell" {
		t.Errorf("after col-1 commit: node.Texts = %v, want Texts[1]=%q", row.Texts, "Cell")
	}
	if got.hits != 2 || got.col != 1 || got.text != "Cell" {
		t.Errorf("OnCellEdited(col 1): hits=%d col=%d text=%q; want 2, 1, Cell", got.hits, got.col, got.text)
	}
}

// TestFormatCellText covers the built-in number / boolean / date / datetime
// formatters and confirms unknown types and empty CellType pass through.
func TestFormatCellText(t *testing.T) {
	cases := []struct {
		text, cellType, want string
	}{
		// number — integer stored as float
		{"42", "number", "42"},
		{"42.0", "number", "42"},
		{"3.14", "number", "3.14"},
		{"", "number", ""},
		{"notnum", "number", "notnum"},
		// boolean
		{"true", "boolean", "Yes"},
		{"TRUE", "boolean", "Yes"},
		{"1", "boolean", "Yes"},
		{"yes", "boolean", "Yes"},
		{"false", "boolean", "No"},
		{"0", "boolean", "No"},
		{"no", "boolean", "No"},
		{"", "boolean", "No"},
		{"maybe", "boolean", "maybe"}, // unknown → pass-through
		// date
		{"2024-01-15", "date", "Jan 15, 2024"},
		{"2024-01-15T10:30:00Z", "date", "Jan 15, 2024"},
		{"", "date", ""},
		{"notadate", "date", "notadate"},
		// datetime
		{"2024-01-15T14:05:00Z", "datetime", "Jan 15, 2024 2:05 PM"},
		{"", "datetime", ""},
		// unknown / empty type — pass-through
		{"hello", "", "hello"},
		{"hello", "Label", "hello"},
	}
	for _, c := range cases {
		if got := formatCellText(c.text, c.cellType); got != c.want {
			t.Errorf("formatCellText(%q, %q) = %q; want %q", c.text, c.cellType, got, c.want)
		}
	}
}

// TestTree_CopySelectionToClipboard verifies Ctrl+C in row-selection mode
// produces TSV with one row per selected node in visible order.
func TestTree_CopySelectionToClipboard(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	tw := NewTable("t")
	tw.Selection = SelectionMulti
	tw.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tw.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "alpha", Label: "alpha", Texts: []string{"", "1"}},
		{Key: "beta", Label: "beta", Texts: []string{"", "2"}},
		{Key: "gamma", Label: "gamma", Texts: []string{"", "3"}},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})

	for _, n := range tw.VisibleNodes() {
		switch tw.RowKeyOf(n) {
		case "alpha", "gamma":
			tw.SetSelected(n, true)
		}
	}
	tw.copySelectionToClipboard()

	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard: %v", err)
	}
	want := "alpha\t1\ngamma\t3"
	if got != want {
		t.Errorf("clipboard = %q; want %q", got, want)
	}
}
